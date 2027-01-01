import type { PreviewState, ReplayFrame } from '@/types/play';
import { useCallback, useEffect, useRef, useState } from 'react';

const FRAME_MS = 500;
const PAUSE_MS = 700;

export type ShowMePhase = 'plan' | 'pause' | 'refute' | 'done';

export type ShowMeState = {
    active: boolean;
    phase: ShowMePhase;
    previewState: PreviewState | null;
};

export function useShowMeReplay() {
    const [showMe, setShowMe] = useState<ShowMeState>({
        active: false,
        phase: 'done',
        previewState: null,
    });
    const timersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
    const runIdRef = useRef(0);

    const clearTimers = useCallback(() => {
        for (const id of timersRef.current) {
            clearTimeout(id);
        }
        timersRef.current = [];
    }, []);

    const cancelShowMe = useCallback(() => {
        runIdRef.current += 1;
        clearTimers();
        setShowMe({ active: false, phase: 'done', previewState: null });
    }, [clearTimers]);

    const frameToPreview = useCallback((frame: ReplayFrame, label: string): PreviewState => {
        return {
            fen: frame.fen,
            last_move: { from: frame.from, to: frame.to },
            check_square: frame.check_square || null,
            label,
        };
    }, []);

    const startCoachShowLine = useCallback(
        (frames: ReplayFrame[], label?: string) => {
            if (!frames?.length) {
                return;
            }
            cancelShowMe();
            const runId = ++runIdRef.current;

            let index = 0;
            const schedule = (fn: () => void, ms: number) => {
                const id = setTimeout(fn, ms);
                timersRef.current.push(id);
            };

            const playNext = () => {
                if (runId !== runIdRef.current) {
                    return;
                }
                if (index >= frames.length) {
                    schedule(() => {
                        if (runId === runIdRef.current) {
                            cancelShowMe();
                        }
                    }, PAUSE_MS);
                    return;
                }
                const frame = frames[index]!;
                index += 1;
                setShowMe({
                    active: true,
                    phase: 'refute',
                    previewState: frameToPreview(frame, label?.trim() || `Line — ${frame.san}`),
                });
                schedule(playNext, FRAME_MS);
            };

            playNext();
        },
        [cancelShowMe, frameToPreview],
    );

    const showCoachLineFrame = useCallback(
        (frame: ReplayFrame, label?: string) => {
            clearTimers();
            runIdRef.current += 1;
            setShowMe({
                active: true,
                phase: 'refute',
                previewState: frameToPreview(frame, label?.trim() || `Line — ${frame.san}`),
            });
        },
        [clearTimers, frameToPreview],
    );

    const startShowMe = useCallback(
        (
            planFrames: ReplayFrame[],
            refutationFrames: ReplayFrame[],
            options?: { anchorFen?: string; anchorLabel?: string },
        ) => {
            cancelShowMe();
            const runId = ++runIdRef.current;
            const allPlan = planFrames ?? [];
            const allRefute = refutationFrames ?? [];

            if (allPlan.length === 0 && allRefute.length === 0 && !options?.anchorFen) {
                return;
            }

            let index = 0;

            const schedule = (fn: () => void, ms: number) => {
                const id = setTimeout(fn, ms);
                timersRef.current.push(id);
            };

            const showFrame = (frame: ReplayFrame, phase: ShowMePhase, label: string, next: () => void) => {
                if (runId !== runIdRef.current) {
                    return;
                }
                setShowMe({
                    active: true,
                    phase,
                    previewState: frameToPreview(frame, label),
                });
                schedule(next, FRAME_MS);
            };

            const playPlan = () => {
                if (index >= allPlan.length) {
                    if (allRefute.length === 0) {
                        cancelShowMe();
                        return;
                    }
                    setShowMe((s) => ({ ...s, phase: 'pause' }));
                    schedule(playRefute, PAUSE_MS);
                    return;
                }
                const frame = allPlan[index]!;
                index += 1;
                showFrame(frame, 'plan', `Plan — ${frame.san}`, playPlan);
            };

            let refIndex = 0;
            const playRefute = () => {
                if (runId !== runIdRef.current) {
                    return;
                }
                if (refIndex >= allRefute.length) {
                    schedule(() => {
                        if (runId === runIdRef.current) {
                            cancelShowMe();
                        }
                    }, PAUSE_MS);
                    return;
                }
                const frame = allRefute[refIndex]!;
                refIndex += 1;
                showFrame(frame, 'refute', `Refutation — ${frame.san}`, playRefute);
            };

            const anchorFen = options?.anchorFen;
            if (anchorFen) {
                setShowMe({
                    active: true,
                    phase: 'plan',
                    previewState: {
                        fen: anchorFen,
                        last_move: null,
                        check_square: null,
                        label: options?.anchorLabel ?? 'Saved plan',
                    },
                });
                schedule(playPlan, FRAME_MS);
                return;
            }

            setShowMe({ active: true, phase: 'plan', previewState: null });
            playPlan();
        },
        [cancelShowMe, frameToPreview],
    );

    useEffect(() => {
        return () => clearTimers();
    }, [clearTimers]);

    return {
        showMe,
        startShowMe,
        startCoachShowLine,
        showCoachLineFrame,
        cancelShowMe,
    };
}