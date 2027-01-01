import type { PlayApiClient } from '@/lib/playApi';
import type {
    LegalMovesMap,
    MaterialSnapshot,
    PlanCheckResponse,
    PlanLegalResponse,
} from '@/types/play';
import { useCallback, useRef, useState } from 'react';

export type PlanStopReason = 'eight_plies' | 'game_over';

export type PlanMoveEntry = {
    uci: string;
    san: string;
    from: string;
    to: string;
};

export type PlanModeState = {
    active: boolean;
    anchorGeneration: number;
    startFen: string;
    moves: PlanMoveEntry[];
    fen: string;
    turn: 'white' | 'black';
    legal_moves: LegalMovesMap;
    ply_count: number;
    san_list: string[];
    is_game_over: boolean;
    termination: string;
    check_square: string;
    last_move?: { from: string; to: string } | null;
    material: MaterialSnapshot;
    note: string;
    busy: boolean;
    stopReason: PlanStopReason | null;
};

const emptyMaterial: MaterialSnapshot = {
    white_captured: [],
    black_captured: [],
    white_material: 39,
    black_material: 39,
    white_delta: 0,
    black_delta: 0,
    material_delta: 0,
};

function stopReasonFromLegal(res: PlanLegalResponse): PlanStopReason | null {
    if (res.is_game_over) {
        return 'game_over';
    }
    if (res.ply_count >= 8) {
        return 'eight_plies';
    }
    return null;
}

function applyLegalToState(
    prev: PlanModeState,
    res: PlanLegalResponse,
    moves: PlanMoveEntry[],
): PlanModeState {
    const lastMove = res.last_move
        ? { from: res.last_move.from, to: res.last_move.to }
        : null;
    const movesWithSan = moves.map((m, i) => ({
        ...m,
        san: res.san_list[i] ?? m.san,
    }));
    return {
        ...prev,
        moves: movesWithSan,
        fen: res.fen,
        turn: res.turn,
        legal_moves: res.legal_moves,
        ply_count: res.ply_count,
        san_list: res.san_list,
        is_game_over: res.is_game_over,
        termination: res.termination,
        check_square: res.check_square,
        last_move: lastMove,
        material: res.material,
        busy: false,
        stopReason: stopReasonFromLegal(res),
    };
}

export type UsePlanModeOptions = {
    api: PlayApiClient;
    getLiveGeneration: () => number;
    startFen: string;
    onError?: (message: string) => void;
    onAfterCheck?: () => void | Promise<void>;
};

export function usePlanMode({
    api,
    getLiveGeneration,
    startFen,
    onError,
    onAfterCheck,
}: UsePlanModeOptions) {
    const [planMode, setPlanMode] = useState<PlanModeState | null>(null);
    const [planResult, setPlanResult] = useState<PlanCheckResponse | null>(null);
    const inflightRef = useRef(0);
    const planEpochRef = useRef(0);

    const invalidate = useCallback(() => {
        planEpochRef.current += 1;
        inflightRef.current += 1;
        setPlanMode(null);
        setPlanResult(null);
    }, []);

    const clearVerdict = useCallback(() => {
        setPlanResult(null);
    }, []);

    const runLegal = useCallback(
        async (
            anchorGeneration: number,
            movesUci: string[],
            movesDetailed: PlanMoveEntry[],
            note: string,
        ) => {
            const ticket = ++inflightRef.current;
            setPlanMode((s) => (s ? { ...s, busy: true } : s));

            try {
                const res = await api.postPlanLegal(anchorGeneration, movesUci);
                if (ticket !== inflightRef.current) {
                    return;
                }
                if (getLiveGeneration() !== anchorGeneration) {
                    return;
                }
                setPlanMode((s) => {
                    if (!s || s.anchorGeneration !== anchorGeneration) {
                        return s;
                    }
                    return applyLegalToState(
                        { ...s, note, busy: false },
                        res,
                        movesDetailed,
                    );
                });
            } catch (err) {
                if (ticket !== inflightRef.current) {
                    return;
                }
                setPlanMode((s) => (s ? { ...s, busy: false } : s));
                onError?.(err instanceof Error ? err.message : 'Plan legal request failed');
            }
        },
        [api, getLiveGeneration, onError],
    );

    const enterPlan = useCallback(() => {
        const anchorGeneration = getLiveGeneration();
        const initial: PlanModeState = {
            active: true,
            anchorGeneration,
            startFen,
            moves: [],
            fen: startFen,
            turn: 'white',
            legal_moves: {},
            ply_count: 0,
            san_list: [],
            is_game_over: false,
            termination: '',
            check_square: '',
            last_move: null,
            material: emptyMaterial,
            note: '',
            busy: true,
            stopReason: null,
        };
        setPlanResult(null);
        setPlanMode(initial);
        void runLegal(anchorGeneration, [], [], '');
    }, [getLiveGeneration, runLegal, startFen]);

    const cancelPlan = useCallback(() => {
        invalidate();
    }, [invalidate]);

    const setNote = useCallback((note: string) => {
        setPlanMode((s) => (s ? { ...s, note } : s));
    }, []);

    const stepMove = useCallback(
        (uci: string, from: string, to: string) => {
            setPlanMode((current) => {
                if (!current?.active || current.busy || current.stopReason) {
                    return current;
                }
                const movesUci = [...current.moves.map((m) => m.uci), uci];
                const movesDetailed: PlanMoveEntry[] = [
                    ...current.moves,
                    { uci, san: '', from, to },
                ];
                void runLegal(current.anchorGeneration, movesUci, movesDetailed, current.note);
                return { ...current, busy: true };
            });
        },
        [runLegal],
    );

    const undoPlan = useCallback(() => {
        setPlanMode((current) => {
            if (!current?.active || current.busy || current.moves.length === 0) {
                return current;
            }
            const shorter = current.moves.slice(0, -1);
            const movesUci = shorter.map((m) => m.uci);
            void runLegal(current.anchorGeneration, movesUci, shorter, current.note);
            return { ...current, busy: true };
        });
    }, [runLegal]);

    const submitDone = useCallback(() => {
        setPlanMode((current) => {
            if (!current?.active || current.busy || current.ply_count < 1) {
                return current;
            }
            const epochAtSubmit = planEpochRef.current;
            const anchorGeneration = current.anchorGeneration;
            const movesUci = current.moves.map((m) => m.uci);
            const note = current.note;

            void (async () => {
                try {
                    const result = await api.postPlanCheck(anchorGeneration, movesUci, note);
                    if (epochAtSubmit !== planEpochRef.current) {
                        return;
                    }
                    if (getLiveGeneration() !== anchorGeneration) {
                        return;
                    }
                    setPlanResult(result);
                    setPlanMode(null);
                    await onAfterCheck?.();
                } catch (err) {
                    if (epochAtSubmit !== planEpochRef.current) {
                        return;
                    }
                    setPlanMode((s) => (s ? { ...s, busy: false } : s));
                    onError?.(err instanceof Error ? err.message : 'Plan check failed');
                }
            })();

            return { ...current, busy: true };
        });
    }, [api, getLiveGeneration, onAfterCheck, onError]);

    return {
        planMode,
        planResult,
        enterPlan,
        cancelPlan,
        setNote,
        stepMove,
        undoPlan,
        submitDone,
        invalidate,
        clearVerdict,
    };
}

/** Plan button enabled: prefer server `can_plan`; else active game with legal moves (no FEN turn inference). */
export function canEnterPlan(live: {
    status: string;
    can_plan?: boolean;
    legal_moves: LegalMovesMap;
}): boolean {
    if (live.can_plan !== undefined) {
        return live.can_plan;
    }
    // Conservative fallback when backend has not shipped `can_plan` yet.
    return live.status === 'active' && Object.keys(live.legal_moves).length > 0;
}