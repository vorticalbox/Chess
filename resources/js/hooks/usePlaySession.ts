import {
    createPlayApi,
    PlayApiError,
    shouldAcceptStatus,
    type PlayApiClient,
} from '@/lib/playApi';
import type { PlayStatus, PreviewState } from '@/types/play';
import { historyFrameToPreview } from '@/lib/playPreview';
import { useCallback, useMemo, useRef, useState } from 'react';

const EVAL_STORAGE_KEY = 'chess-coach-eval-visible';
const AUDIO_STORAGE_KEY = 'chess-coach-audio-muted';

function readBoolStorage(key: string, defaultValue: boolean): boolean {
    if (typeof window === 'undefined') {
        return defaultValue;
    }
    const raw = window.localStorage.getItem(key);
    if (raw === null) {
        return defaultValue;
    }
    return raw === '1' || raw === 'true';
}

function writeBoolStorage(key: string, value: boolean): void {
    if (typeof window === 'undefined') {
        return;
    }
    window.localStorage.setItem(key, value ? '1' : '0');
}

export type UsePlaySessionOptions = {
    initial: PlayStatus;
    api?: PlayApiClient;
    onMovePlayed?: (uci: string) => void;
};

export function usePlaySession({ initial, api = createPlayApi(), onMovePlayed }: UsePlaySessionOptions) {
    const [liveState, setLiveState] = useState<PlayStatus>(initial);
    const [previewPly, setPreviewPly] = useState<number | null>(null);
    const [flipOverride, setFlipOverride] = useState<'white' | 'black' | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [evalVisible, setEvalVisibleState] = useState(() => readBoolStorage(EVAL_STORAGE_KEY, false));
    const [audioMuted, setAudioMutedState] = useState(() => readBoolStorage(AUDIO_STORAGE_KEY, false));

    const generationRef = useRef(initial.generation);
    generationRef.current = liveState.generation;

    const onGenerationChangeRef = useRef<((previous: number, next: number) => void) | null>(null);

    const applyStatus = useCallback((status: PlayStatus) => {
        if (!shouldAcceptStatus(generationRef.current, status.generation)) {
            return false;
        }
        const previousGeneration = generationRef.current;
        const generationChanged = previousGeneration !== status.generation;
        generationRef.current = status.generation;
        setLiveState(status);
        setPreviewPly(null);
        if (generationChanged) {
            onGenerationChangeRef.current?.(previousGeneration, status.generation);
        }
        return true;
    }, []);

    const runMutation = useCallback(
        async <T>(fn: (generation: number) => Promise<T>, onSuccess: (result: T) => void) => {
            setBusy(true);
            setError(null);
            const atRequest = generationRef.current;
            try {
                const result = await fn(atRequest);
                onSuccess(result);
            } catch (err) {
                if (err instanceof PlayApiError && err.status === 400) {
                    setError('Session changed elsewhere — refresh the page.');
                } else {
                    setError(err instanceof Error ? err.message : 'Request failed');
                }
            } finally {
                setBusy(false);
            }
        },
        [],
    );

    const submitMove = useCallback(
        (uci: string) => {
            void runMutation(
                (generation) => api.postMove(generation, uci),
                (response) => {
                    if (!shouldAcceptStatus(generationRef.current, response.status.generation)) {
                        return;
                    }
                    applyStatus(response.status);
                    onMovePlayed?.(uci);
                    const coachPly = response.grade.ply ?? response.status.history.length;
                    void api
                        .postMoveCoach(response.status.generation, coachPly)
                        .then(async () => {
                            try {
                                const status = await api.getStatus();
                                applyStatus(status);
                            } catch {
                                /* status refresh after coach is best-effort */
                            }
                        })
                        .catch(() => {
                            /* keep board state; server may still persist coach */
                        });
                },
            );
        },
        [api, applyStatus, onMovePlayed, runMutation],
    );

    const undo = useCallback(() => {
        void runMutation((g) => api.postUndo(g), (status) => {
            applyStatus(status);
        });
    }, [api, applyStatus, runMutation]);

    const resign = useCallback(() => {
        void runMutation((g) => api.postResign(g), (status) => {
            applyStatus(status);
        });
    }, [api, applyStatus, runMutation]);

    const draw = useCallback(() => {
        void runMutation((g) => api.postDraw(g), (result) => {
            if (!shouldAcceptStatus(generationRef.current, result.status.generation)) {
                return;
            }
            applyStatus(result.status);
            if (!result.accepted) {
                setError('Draw offer declined — keep playing or try again later.');
            }
        });
    }, [api, applyStatus, runMutation]);

    const newGame = useCallback(
        (color: 'white' | 'black', level: string) => {
            void runMutation((g) => api.postNewGame(g, color, level), (status) => {
                applyStatus(status);
            });
        },
        [api, applyStatus, runMutation],
    );

    const changeLevel = useCallback(
        (level: string) => {
            void runMutation((g) => api.postLevel(g, level), (status) => {
                applyStatus(status);
            });
        },
        [api, applyStatus, runMutation],
    );

    const changeModel = useCallback(
        (model: string) => {
            void runMutation((g) => api.postModel(g, model), (status) => {
                applyStatus(status);
            });
        },
        [api, applyStatus, runMutation],
    );

    const loadGame = useCallback(
        (gameId: string) => {
            void runMutation((g) => api.postLoadGame(g, gameId), (status) => {
                applyStatus(status);
            });
        },
        [api, applyStatus, runMutation],
    );

    const refreshStatus = useCallback(async () => {
        try {
            const status = await api.getStatus();
            applyStatus(status);
        } catch {
            /* optional refresh */
        }
    }, [api, applyStatus]);

    const setEvalVisible = useCallback((visible: boolean) => {
        setEvalVisibleState(visible);
        writeBoolStorage(EVAL_STORAGE_KEY, visible);
    }, []);

    const setAudioMuted = useCallback((muted: boolean) => {
        setAudioMutedState(muted);
        writeBoolStorage(AUDIO_STORAGE_KEY, muted);
    }, []);

    const previewState: PreviewState | null = useMemo(() => {
        if (previewPly === null) {
            return null;
        }
        const frame = liveState.history[previewPly];
        if (!frame) {
            return null;
        }
        const label =
            previewPly === 0
                ? 'Start position'
                : frame.san
                  ? `Ply ${previewPly} — ${frame.san}`
                  : `Ply ${previewPly}`;
        return historyFrameToPreview(frame, `Viewing ${label}`);
    }, [liveState.history, previewPly]);

    const clearPreview = useCallback(() => setPreviewPly(null), []);

    const stepPreview = useCallback(
        (delta: number) => {
            setPreviewPly((current) => {
                const base = current ?? liveState.history.length - 1;
                const next = Math.max(0, Math.min(liveState.history.length - 1, base + delta));
                return next;
            });
        },
        [liveState.history.length],
    );

    return {
        liveState,
        previewPly,
        setPreviewPly,
        previewState,
        clearPreview,
        stepPreview,
        flipOverride,
        setFlipOverride,
        busy,
        error,
        setError,
        evalVisible,
        setEvalVisible,
        audioMuted,
        setAudioMuted,
        submitMove,
        undo,
        resign,
        draw,
        newGame,
        changeLevel,
        changeModel,
        loadGame,
        refreshStatus,
        api,
        generationRef,
        setOnGenerationChange: (fn: ((previous: number, next: number) => void) | null) => {
            onGenerationChangeRef.current = fn;
        },
    };
}