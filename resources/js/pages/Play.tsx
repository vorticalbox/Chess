import CapturedPieces from '@/components/play/CapturedPieces';
import ChessBoard from '@/components/play/ChessBoard';
import CoachFeed from '@/components/play/CoachFeed';
import CoachChat from '@/components/play/CoachChat';
import CoachRail from '@/components/play/CoachRail';
import SocraticHintCard from '@/components/play/SocraticHintCard';
import EvalBar from '@/components/play/EvalBar';
import NewGameModal from '@/components/play/NewGameModal';
import PlanModePanel from '@/components/play/PlanModePanel';
import PlanVerdictCard from '@/components/play/PlanVerdictCard';
import PlanningBanner from '@/components/play/PlanningBanner';
import PlayControls from '@/components/play/PlayControls';
import PlayHeader from '@/components/play/PlayHeader';
import PromotionPicker from '@/components/play/PromotionPicker';
import SavedGamesDrawer from '@/components/play/SavedGamesDrawer';
import ForkBanner from '@/components/play/ForkBanner';
import MoveInspectPopover from '@/components/play/MoveInspectPopover';
import { planBranchToCheckResponse } from '@/components/play/SavedPlanCard';
import TopMoveStrip from '@/components/play/TopMoveStrip';
import { useBoardShortcuts } from '@/hooks/useBoardShortcuts';
import { canEnterPlan, usePlanMode } from '@/hooks/usePlanMode';
import { usePlaySession } from '@/hooks/usePlaySession';
import { usePlanChat } from '@/hooks/usePlanChat';
import { useSocraticHint } from '@/hooks/useSocraticHint';
import { hintEntriesFromChat, planCoachEntriesFromChat } from '@/lib/coachChat';
import { useCoachVisualActions } from '@/hooks/useCoachVisualActions';
import { useShowMeReplay } from '@/hooks/useShowMeReplay';
import { createAudioCuePlayer } from '@/lib/audioCues';
import { defaultOrientation, type BoardOrientation } from '@/lib/boardCoords';
import { materialForView } from '@/lib/playPreview';
import type { PlayApiClient } from '@/lib/playApi';
import { PlayApiError } from '@/lib/playApi';
import type {
    LegalMoveOption,
    PlanBranch,
    PlanCoachLevel,
    PlayStatus,
    CoachOpenForkRequest,
    PreviewState,
    SavedGameListItem,
    ShowLineAction,
    UiAction,
} from '@/types/play';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

export type PlayPageProps = PlayStatus & { api?: PlayApiClient };

function findMoveDetails(
    uci: string,
    legal_moves: PlayStatus['legal_moves'],
): { from: string; to: string } | null {
    for (const [from, options] of Object.entries(legal_moves)) {
        const hit = options.find((o) => o.uci === uci);
        if (hit) {
            return { from, to: hit.to };
        }
    }
    return null;
}

export default function Play(props: PlayPageProps) {
    const { api: apiOverride, ...initial } = props;
    const audioRef = useRef(createAudioCuePlayer());
    const [newGameOpen, setNewGameOpen] = useState(false);
    const [gamesOpen, setGamesOpen] = useState(false);
    const [savedGames, setSavedGames] = useState<SavedGameListItem[]>([]);
    const [gamesLoading, setGamesLoading] = useState(false);
    const [promotion, setPromotion] = useState<{
        from: string;
        to: string;
        options: LegalMoveOption[];
        planMode: boolean;
    } | null>(null);

    const {
        liveState,
        previewPly,
        setPreviewPly,
        previewState: historyPreview,
        clearPreview,
        stepPreview,
        flipOverride,
        setFlipOverride,
        busy: sessionBusy,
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
        api,
        generationRef,
        setOnGenerationChange,
        refreshStatus,
    } = usePlaySession({ initial, api: apiOverride });

    const { boardMarks, clearMarks, applyImmediateFromActions } = useCoachVisualActions();
    const { showMe, startShowMe, startCoachShowLine, showCoachLineFrame, cancelShowMe } =
        useShowMeReplay();
    const skipShowMeCancelRef = useRef(false);

    const handleCoachUiActions = useCallback(
        (actions?: UiAction[]) => {
            clearMarks();
            const showLine = applyImmediateFromActions(actions);
            if (showLine?.frames?.length) {
                skipShowMeCancelRef.current = true;
                startCoachShowLine(showLine.frames, showLine.label);
                window.setTimeout(() => {
                    skipShowMeCancelRef.current = false;
                }, 0);
            }
        },
        [applyImmediateFromActions, clearMarks, startCoachShowLine],
    );

    const {
        hintLevel,
        answerRevealed,
        hintBusy,
        hintDisabledBase,
        requestHint,
        revealAnswer,
        resetHintProgress,
    } = useSocraticHint({
        fen: liveState.fen,
        generation: liveState.generation,
        model: liveState.model,
        api,
        onAfterHint: refreshStatus,
        onHintResponse: (response) => handleCoachUiActions(response.ui_actions),
        onError: (msg) => setError(msg),
    });

    const [planCoachBusy, setPlanCoachBusy] = useState(false);

    const { chatBusy, sendMessage, askBestMove } = usePlanChat({
        fen: liveState.fen,
        generation: liveState.generation,
        model: liveState.model,
        api,
        onAfterChat: refreshStatus,
        onChatResponse: (response) => handleCoachUiActions(response.ui_actions),
        onError: (msg) => setError(msg),
    });

    const {
        planMode,
        planResult,
        enterPlan,
        cancelPlan,
        setNote,
        stepMove,
        undoPlan,
        submitDone,
        invalidate: invalidatePlan,
    } = usePlanMode({
        api,
        getLiveGeneration: () => generationRef.current,
        startFen: liveState.fen,
        onError: (msg) => setError(msg),
        onAfterCheck: refreshStatus,
    });

    const [inspectPly, setInspectPly] = useState<number | null>(null);
    const [inspectAnchor, setInspectAnchor] = useState<HTMLElement | null>(null);
    const [inspectParentBranchId, setInspectParentBranchId] = useState('main');
    const [inspectPlanId, setInspectPlanId] = useState<string | null>(null);
    const [forkBusy, setForkBusy] = useState(false);
    const [savedPlanPreview, setSavedPlanPreview] = useState<PreviewState | null>(null);
    const planningActive = Boolean(planMode?.active);
    const showMeActive = showMe.active;
    const planBusy = Boolean(planMode?.busy);

    useEffect(() => {
        if (!showMeActive) {
            return;
        }
        const cancelFromInteraction = (event: Event) => {
            if (skipShowMeCancelRef.current) {
                return;
            }
            const target = event.target;
            if (target instanceof Element && target.closest('[data-testid="plan-show-me"]')) {
                return;
            }
            if (target instanceof Element && target.closest('[data-testid="coach-visual-controls"]')) {
                return;
            }
            cancelShowMe();
        };
        const onKey = (event: KeyboardEvent) => {
            const target = event.target;
            if (
                target instanceof HTMLElement &&
                (target.tagName === 'TEXTAREA' ||
                    target.tagName === 'INPUT' ||
                    target.isContentEditable)
            ) {
                return;
            }
            if (skipShowMeCancelRef.current) {
                return;
            }
            cancelShowMe();
        };
        window.addEventListener('pointerdown', cancelFromInteraction, true);
        window.addEventListener('click', cancelFromInteraction, true);
        window.addEventListener('keydown', onKey);
        return () => {
            window.removeEventListener('pointerdown', cancelFromInteraction, true);
            window.removeEventListener('click', cancelFromInteraction, true);
            window.removeEventListener('keydown', onKey);
        };
    }, [cancelShowMe, showMeActive]);

    const livePly = Math.max(0, liveState.history.length - 1);
    const gameActive = liveState.status === 'active';

    const displayMaterial = useMemo(() => {
        if (planningActive && planMode) {
            return planMode.material;
        }
        return materialForView(liveState.material, liveState.history, previewPly);
    }, [planMode, liveState.material, liveState.history, previewPly, planningActive]);

    const boardFen = planningActive && planMode ? planMode.fen : liveState.fen;
    const boardLegal = planningActive && planMode ? planMode.legal_moves : liveState.legal_moves;
    const boardCheck = planningActive && planMode ? planMode.check_square : liveState.check_square;
    const boardLastMove =
        planningActive && planMode ? planMode.last_move : liveState.last_move;

    const showMePreview = showMeActive ? showMe.previewState : null;
    const savedPlanPreviewActive = savedPlanPreview !== null && !showMeActive && !planningActive;
    const historyPreviewActive =
        historyPreview !== null && !showMeActive && !planningActive && !savedPlanPreviewActive;

    const activeBranchId = liveState.game.active_branch_id;
    const forkPly = liveState.fork_ply ?? 0;
    const sandboxLocked = liveState.sandbox_finished === true;
    const inSandboxFork = activeBranchId !== 'main';
    const activeForkLabel =
        liveState.branches.find((b) => b.id === activeBranchId)?.label ?? 'Fork';

    const plansAtInspectPly = useMemo(() => {
        if (inspectPly === null) {
            return [];
        }
        return liveState.plans.filter(
            (p) => p.ply_index === inspectPly && p.branch_id === inspectParentBranchId,
        );
    }, [inspectParentBranchId, inspectPly, liveState.plans]);

    const closeMoveInspect = useCallback(() => {
        setInspectPly(null);
        setInspectAnchor(null);
        setInspectParentBranchId('main');
        setInspectPlanId(null);
        setSavedPlanPreview(null);
    }, []);

    const runBranchMutation = useCallback(
        async (call: (generation: number) => Promise<PlayStatus>): Promise<boolean> => {
            setForkBusy(true);
            setError(null);
            cancelShowMe();
            clearMarks();
            const atRequest = generationRef.current;
            try {
                const status = await call(atRequest);
                generationRef.current = status.generation;
                await refreshStatus();
                clearPreview();
                closeMoveInspect();
                return true;
            } catch (err) {
                if (err instanceof PlayApiError && err.status === 400) {
                    setError('Session changed elsewhere — refresh the page.');
                } else {
                    setError(err instanceof Error ? err.message : 'Branch request failed');
                }
                return false;
            } finally {
                setForkBusy(false);
            }
        },
        [cancelShowMe, clearMarks, clearPreview, closeMoveInspect, refreshStatus, setError],
    );

    const handleCoachReplayLine = useCallback(
        (action: ShowLineAction) => {
            skipShowMeCancelRef.current = true;
            clearPreview();
            closeMoveInspect();
            startCoachShowLine(action.frames, action.label);
            window.setTimeout(() => {
                skipShowMeCancelRef.current = false;
            }, 0);
        },
        [clearPreview, closeMoveInspect, startCoachShowLine],
    );

    const handleCoachLineStep = useCallback(
        (action: ShowLineAction, frameIndex: number) => {
            const frame = action.frames[frameIndex];
            if (!frame) {
                return;
            }
            skipShowMeCancelRef.current = true;
            showCoachLineFrame(frame, action.label);
            window.setTimeout(() => {
                skipShowMeCancelRef.current = false;
            }, 0);
        },
        [showCoachLineFrame],
    );

    const handleCoachOpenFork = useCallback(
        (request: CoachOpenForkRequest) => {
            void runBranchMutation((generation) =>
                api.postBranchFork(
                    generation,
                    request.branch_id,
                    request.ply_index,
                    request.label,
                    request.seed_moves,
                ),
            );
        },
        [api, runBranchMutation],
    );

    const backToLiveFromInspect = useCallback(() => {
        clearPreview();
        cancelShowMe();
        closeMoveInspect();
    }, [cancelShowMe, clearPreview, closeMoveInspect]);

    useEffect(() => {
        setOnGenerationChange(() => {
            invalidatePlan();
            resetHintProgress();
            closeMoveInspect();
            clearMarks();
            cancelShowMe();
        });
        return () => setOnGenerationChange(null);
    }, [
        cancelShowMe,
        clearMarks,
        closeMoveInspect,
        invalidatePlan,
        resetHintProgress,
        setOnGenerationChange,
    ]);

    const boardDisabled =
        sessionBusy ||
        forkBusy ||
        sandboxLocked ||
        planBusy ||
        (!gameActive && !planningActive) ||
        (planningActive && (planBusy || Boolean(planMode?.stopReason))) ||
        (historyPreviewActive && !planningActive) ||
        showMeActive;

    const planButtonEnabled =
        gameActive &&
        liveState.can_plan !== false &&
        !sandboxLocked &&
        canEnterPlan(liveState) &&
        !sessionBusy &&
        !forkBusy &&
        !planBusy &&
        previewPly === null &&
        !planningActive;

    const hintEntries = useMemo(() => hintEntriesFromChat(liveState.chat), [liveState.chat]);

    const planCoachSteps = useMemo(
        () => (planResult ? planCoachEntriesFromChat(liveState.chat, planResult.plan_id) : []),
        [liveState.chat, planResult],
    );

    const hintControlDisabled =
        planningActive ||
        sessionBusy ||
        forkBusy ||
        sandboxLocked ||
        liveState.can_hint === false ||
        hintBusy ||
        planCoachBusy ||
        chatBusy ||
        !gameActive ||
        hintDisabledBase;

    const planChatDisabled =
        !gameActive ||
        sandboxLocked ||
        sessionBusy ||
        planningActive ||
        showMeActive ||
        chatBusy;

    const handlePlanCoach = useCallback(
        async (level: PlanCoachLevel) => {
            if (!planResult || planCoachBusy) {
                return;
            }
            setPlanCoachBusy(true);
            setError(null);
            try {
                const response = await api.postPlanCoach(
                    generationRef.current,
                    planResult.plan_id,
                    level,
                    liveState.model,
                );
                handleCoachUiActions(response.ui_actions);
                await refreshStatus();
            } catch (err) {
                setError(err instanceof Error ? err.message : 'Plan coaching failed');
            } finally {
                setPlanCoachBusy(false);
            }
        },
        [api, handleCoachUiActions, liveState.model, planCoachBusy, planResult, refreshStatus, setError],
    );

    const orientation: BoardOrientation = useMemo(() => {
        if (flipOverride) {
            return flipOverride;
        }
        return defaultOrientation(liveState.human_color);
    }, [flipOverride, liveState.human_color]);

    const loadGamesList = useCallback(async () => {
        setGamesLoading(true);
        try {
            const res = await api.getGames();
            setSavedGames(res.games);
        } finally {
            setGamesLoading(false);
        }
    }, [api]);

    const openGamesDrawer = useCallback(() => {
        setGamesOpen(true);
        void loadGamesList();
    }, [loadGamesList]);

    const handleFlip = useCallback(() => {
        setFlipOverride((prev) => {
            const current = prev ?? defaultOrientation(liveState.human_color);
            return current === 'white' ? 'black' : 'white';
        });
    }, [liveState.human_color, setFlipOverride]);

    const handleLiveMove = useCallback(
        (uci: string) => {
            setPromotion(null);
            clearMarks();
            cancelShowMe();
            submitMove(uci);
            if (!audioMuted) {
                audioRef.current.play('move');
            }
        },
        [audioMuted, cancelShowMe, clearMarks, submitMove],
    );

    const handleBoardMove = useCallback(
        (uci: string) => {
            if (showMeActive) {
                cancelShowMe();
                return;
            }
            if (planningActive && planMode) {
                const details = findMoveDetails(uci, planMode.legal_moves);
                const from = promotion?.from ?? details?.from ?? uci.slice(0, 2);
                const to = promotion?.to ?? details?.to ?? uci.slice(2, 4);
                setPromotion(null);
                stepMove(uci, from, to);
                if (!audioMuted) {
                    audioRef.current.play('move');
                }
                return;
            }
            handleLiveMove(uci);
        },
        [
            audioMuted,
            cancelShowMe,
            handleLiveMove,
            planMode,
            planningActive,
            promotion,
            showMeActive,
            stepMove,
        ],
    );

    const handleEnterPlan = useCallback(() => {
        clearPreview();
        cancelShowMe();
        clearMarks();
        enterPlan();
    }, [cancelShowMe, clearMarks, clearPreview, enterPlan]);

    const wrapLiveMutation = useCallback(
        (fn: () => void) => {
            invalidatePlan();
            cancelShowMe();
            clearMarks();
            fn();
        },
        [cancelShowMe, clearMarks, invalidatePlan],
    );

    const startShowMeReplay = useCallback(() => {
        if (!planResult) {
            return;
        }
        skipShowMeCancelRef.current = true;
        clearPreview();
        closeMoveInspect();
        startShowMe(planResult.show_me.plan_frames, planResult.show_me.refutation_frames);
        window.setTimeout(() => {
            skipShowMeCancelRef.current = false;
        }, 0);
    }, [clearPreview, closeMoveInspect, planResult, startShowMe]);

    const reopenSavedPlan = useCallback((plan: PlanBranch) => {
        const parsed = planBranchToCheckResponse(plan);
        if (!parsed) {
            return;
        }
        setInspectPlanId(plan.id);
        setSavedPlanPreview({
            fen: plan.start_fen,
            last_move: null,
            check_square: null,
            label: `Saved plan · ply ${plan.ply_index}`,
        });
    }, []);

    const startSavedPlanShowMe = useCallback(
        (plan: PlanBranch) => {
            const parsed = planBranchToCheckResponse(plan);
            if (!parsed) {
                return;
            }
            skipShowMeCancelRef.current = true;
            setPreviewPly(null);
            setSavedPlanPreview(null);
            startShowMe(parsed.show_me.plan_frames, parsed.show_me.refutation_frames, {
                anchorFen: plan.start_fen,
                anchorLabel: `Saved plan · ply ${plan.ply_index}`,
            });
            window.setTimeout(() => {
                skipShowMeCancelRef.current = false;
            }, 0);
        },
        [setPreviewPly, startShowMe],
    );

    const copyPgn = useCallback(async () => {
        const text = await api.getPgn();
        await navigator.clipboard.writeText(text);
    }, [api]);

    const downloadPgn = useCallback(async () => {
        const text = await api.getPgn();
        const blob = new Blob([text], { type: 'application/x-chess-pgn' });
        const url = URL.createObjectURL(blob);
        const anchor = document.createElement('a');
        anchor.href = url;
        anchor.download = `chess-coach-${liveState.game.id}.pgn`;
        anchor.click();
        URL.revokeObjectURL(url);
    }, [api, liveState.game.id]);

    useBoardShortcuts(
        {
            onPrev: () => {
                if (showMeActive || planningActive) {
                    return;
                }
                stepPreview(-1);
            },
            onNext: () => {
                if (showMeActive || planningActive) {
                    return;
                }
                stepPreview(1);
            },
            onHome: () => {
                if (showMeActive || planningActive) {
                    return;
                }
                setPreviewPly(0);
            },
            onEnd: () => {
                if (showMeActive || planningActive) {
                    return;
                }
                clearPreview();
            },
            onEscape: () => {
                if (inspectPly !== null) {
                    backToLiveFromInspect();
                    return;
                }
                if (planningActive) {
                    cancelPlan();
                }
                if (showMeActive) {
                    cancelShowMe();
                }
                clearPreview();
                setPromotion(null);
                setNewGameOpen(false);
                setGamesOpen(false);
            },
        },
        true,
    );

    useEffect(() => {
        if (inspectPly === null) {
            return;
        }
        const onPointerDown = (event: PointerEvent) => {
            const target = event.target;
            if (!(target instanceof Node)) {
                return;
            }
            if (inspectAnchor?.contains(target)) {
                return;
            }
            if (target instanceof Element && target.closest('[data-testid="move-inspect-popover"]')) {
                return;
            }
            backToLiveFromInspect();
        };
        window.addEventListener('pointerdown', onPointerDown, true);
        return () => window.removeEventListener('pointerdown', onPointerDown, true);
    }, [backToLiveFromInspect, inspectAnchor, inspectPly]);

    const combinedPreview =
        showMePreview ??
        (savedPlanPreviewActive ? savedPlanPreview : null) ??
        (historyPreviewActive ? historyPreview : null);

    return (
        <div className="min-h-screen bg-[var(--play-canvas,#0b1120)] text-slate-100">
            <PlayHeader
                status={liveState}
                busy={sessionBusy}
                evalVisible={evalVisible}
                audioMuted={audioMuted}
                onLevelChange={(level) => wrapLiveMutation(() => changeLevel(level))}
                onModelChange={changeModel}
                onToggleEval={() => setEvalVisible(!evalVisible)}
                onToggleAudio={() => setAudioMuted(!audioMuted)}
                onOpenGames={openGamesDrawer}
            />

            <div data-testid="top-move-strip-wrap">
                <TopMoveStrip
                    history={liveState.history}
                    activePly={previewPly ?? livePly}
                    livePly={livePly}
                    activeBranchId={activeBranchId}
                    branches={liveState.branches}
                    forkPly={forkPly}
                    plans={liveState.plans}
                    onSelectPly={(ply, anchor, parentBranchId) => {
                        if (!planningActive && !showMeActive) {
                            setPreviewPly(ply);
                            setInspectPly(ply);
                            setInspectAnchor(anchor);
                            setInspectParentBranchId(parentBranchId);
                            setInspectPlanId(null);
                            setSavedPlanPreview(null);
                        }
                    }}
                    onBackToLive={() => {
                        clearPreview();
                        closeMoveInspect();
                    }}
                    onReturnToMainline={() => {
                        void runBranchMutation((generation) => api.postBranchSwitch(generation, 'main'));
                    }}
                    onSwitchBranch={(branchId) => {
                        void runBranchMutation((generation) => api.postBranchSwitch(generation, branchId));
                    }}
                />
                <MoveInspectPopover
                    open={inspectPly !== null}
                    anchorEl={inspectAnchor}
                    ply={inspectPly ?? 0}
                    parentBranchId={inspectParentBranchId}
                    branches={liveState.branches}
                    plans={plansAtInspectPly}
                    selectedPlanId={inspectPlanId}
                    forkBusy={forkBusy}
                    onSelectPlan={(planId) => {
                        const plan = plansAtInspectPly.find((p) => p.id === planId);
                        if (plan) {
                            reopenSavedPlan(plan);
                        }
                    }}
                    onShowMe={(plan) => startSavedPlanShowMe(plan)}
                    onBackToList={() => {
                        setInspectPlanId(null);
                        setSavedPlanPreview(null);
                    }}
                    onBackToLive={backToLiveFromInspect}
                    onForkFromHere={(label) => {
                        if (inspectPly === null) {
                            return Promise.resolve(false);
                        }
                        return runBranchMutation((generation) =>
                            api.postBranchFork(
                                generation,
                                inspectParentBranchId,
                                inspectPly,
                                label || 'Fork',
                            ),
                        );
                    }}
                    onSwitchToFork={(branchId) => {
                        void runBranchMutation((generation) => api.postBranchSwitch(generation, branchId));
                    }}
                    onDeleteFork={(branchId) => {
                        void runBranchMutation((generation) => api.postBranchDelete(generation, branchId));
                    }}
                />
            </div>

            {error ? (
                <p className="bg-amber-500/10 px-4 py-2 text-center text-sm text-amber-300" role="alert">
                    {error}
                </p>
            ) : null}

            <div className="mx-auto grid max-w-7xl gap-4 p-4 lg:grid-cols-[minmax(0,1fr)_minmax(280px,360px)]">
                <section aria-label="Board zone" className="flex flex-col gap-2">
                    {inSandboxFork && !planningActive ? (
                        <ForkBanner activeLabel={activeForkLabel} />
                    ) : null}
                    {planningActive ? (
                        <PlanningBanner
                            stopReason={planMode?.stopReason ?? null}
                            termination={planMode?.termination}
                        />
                    ) : null}
                    {savedPlanPreview?.label && savedPlanPreviewActive ? (
                        <p
                            className="text-center text-xs text-amber-300"
                            data-testid="saved-plan-preview-pill"
                            data-preview-fen={savedPlanPreview.fen}
                        >
                            {savedPlanPreview.label} — Back to live
                        </p>
                    ) : null}
                    {historyPreview?.label && historyPreviewActive ? (
                        <p className="text-center text-xs text-sky-300" data-testid="preview-pill">
                            {historyPreview.label} — Back to live
                        </p>
                    ) : null}
                    <CapturedPieces material={displayMaterial} humanColor={liveState.human_color} side="opponent" />
                    <div className="flex flex-wrap items-center justify-center gap-2">
                        <button
                            type="button"
                            data-testid="clear-marks"
                            className="rounded border border-slate-600 px-3 py-1 text-xs text-slate-300 hover:bg-slate-800 disabled:opacity-40"
                            disabled={
                                boardMarks.highlights.length === 0 && boardMarks.arrows.length === 0
                            }
                            onClick={() => clearMarks()}
                        >
                            Clear marks
                        </button>
                    </div>
                    <div className="flex items-stretch justify-center gap-3">
                        <EvalBar boardEval={liveState.board_eval} visible={evalVisible} />
                        <ChessBoard
                            fen={boardFen}
                            legal_moves={combinedPreview ? {} : boardLegal}
                            human_color={liveState.human_color}
                            orientation={orientation}
                            check_square={boardCheck}
                            last_move={boardLastMove}
                            previewState={combinedPreview}
                            annotationHighlights={boardMarks.highlights}
                            annotationArrows={boardMarks.arrows}
                            disabled={boardDisabled}
                            size={520}
                            onBoardInteraction={() => {
                                if (showMeActive) {
                                    cancelShowMe();
                                }
                            }}
                            onMove={handleBoardMove}
                            onPromotionRequired={(from, to, options) =>
                                setPromotion({ from, to, options, planMode: planningActive })
                            }
                        />
                    </div>
                    <CapturedPieces material={displayMaterial} humanColor={liveState.human_color} side="player" />
                    {planningActive && planMode ? (
                        <PlanModePanel
                            note={planMode.note}
                            plyCount={planMode.ply_count}
                            busy={planMode.busy}
                            onNoteChange={setNote}
                            onUndo={undoPlan}
                            onDone={submitDone}
                            onCancel={cancelPlan}
                        />
                    ) : null}
                    <PlayControls
                        undoEnabled={liveState.undo_enabled && !sandboxLocked}
                        canOfferDraw={liveState.can_offer_draw && !sandboxLocked}
                        gameActive={gameActive && !sandboxLocked}
                        busy={sessionBusy || forkBusy}
                        planEnabled={planButtonEnabled}
                        planningActive={planningActive}
                        hintDisabled={hintControlDisabled}
                        onPlan={handleEnterPlan}
                        onHint={() => void requestHint()}
                        onUndo={() => wrapLiveMutation(undo)}
                        onFlip={handleFlip}
                        onResign={() => wrapLiveMutation(resign)}
                        onDraw={() => wrapLiveMutation(draw)}
                        onNewGame={() => setNewGameOpen(true)}
                        onCopyPgn={copyPgn}
                        onDownloadPgn={downloadPgn}
                    />
                </section>

                <section
                    aria-label="Coach rail"
                    className="flex min-h-[320px] max-h-[min(720px,calc(100vh-10rem))] flex-col"
                    data-testid="coach-rail"
                >
                    <div className="min-h-0 flex-1 overflow-y-auto">
                        {planResult ? (
                            <PlanVerdictCard
                                result={planResult}
                                coachSteps={planCoachSteps}
                                coachBusy={planCoachBusy}
                                branches={liveState.branches}
                                onShowMe={() => startShowMeReplay()}
                                onCoachLevel={(level) => void handlePlanCoach(level)}
                                onReplayLine={handleCoachReplayLine}
                                onLineStep={handleCoachLineStep}
                                onOpenFork={handleCoachOpenFork}
                            />
                        ) : null}
                        <CoachRail
                            chat={liveState.chat}
                            excludePlanId={planResult?.plan_id}
                            branches={liveState.branches}
                            onReplayLine={handleCoachReplayLine}
                            onLineStep={handleCoachLineStep}
                            onOpenFork={handleCoachOpenFork}
                            socraticActions={
                                gameActive && !planningActive
                                    ? {
                                          hintDisabled: hintControlDisabled,
                                          revealDisabled:
                                              sessionBusy ||
                                              hintBusy ||
                                              planCoachBusy ||
                                              chatBusy ||
                                              answerRevealed,
                                          onRequestHint: () => void requestHint(),
                                          onRevealAnswer: () => void revealAnswer(),
                                      }
                                    : undefined
                            }
                        />
                        {hintEntries.length === 0 && gameActive && !planningActive ? (
                            <SocraticHintCard
                                entry={{
                                    source: 'live',
                                    id: 'hint-shell',
                                    level: hintLevel,
                                    reveal: false,
                                    content:
                                        hintLevel === 0
                                            ? 'Ask for a Socratic hint about this position.'
                                            : '',
                                    fallback: false,
                                    fallback_reason: '',
                                    branch_id: liveState.game.active_branch_id,
                                    ply_index: livePly,
                                    fen: liveState.fen,
                                }}
                                branches={liveState.branches}
                                showActions
                                hintDisabled={hintControlDisabled}
                                revealDisabled={
                                    sessionBusy ||
                                    hintBusy ||
                                    planCoachBusy ||
                                    chatBusy ||
                                    answerRevealed ||
                                    hintLevel === 0
                                }
                                onRequestHint={() => void requestHint()}
                                onRevealAnswer={() => void revealAnswer()}
                                onReplayLine={handleCoachReplayLine}
                                onLineStep={handleCoachLineStep}
                                onOpenFork={handleCoachOpenFork}
                            />
                        ) : null}
                        <CoachFeed cards={liveState.coaching_cards} />
                        <CoachChat
                            chat={liveState.chat}
                            busy={chatBusy}
                            disabled={planChatDisabled}
                            logOnly
                            branches={liveState.branches}
                            onSend={sendMessage}
                            onAskBestMove={askBestMove}
                            onReplayLine={handleCoachReplayLine}
                            onLineStep={handleCoachLineStep}
                            onOpenFork={handleCoachOpenFork}
                        />
                    </div>
                    <CoachChat
                        chat={liveState.chat}
                        busy={chatBusy}
                        disabled={planChatDisabled}
                        composerOnly
                        onSend={sendMessage}
                        onAskBestMove={askBestMove}
                        onReplayLine={handleCoachReplayLine}
                        onLineStep={handleCoachLineStep}
                        onOpenFork={handleCoachOpenFork}
                    />
                </section>
            </div>

            <PromotionPicker
                open={Boolean(promotion)}
                from={promotion?.from ?? ''}
                to={promotion?.to ?? ''}
                options={promotion?.options ?? []}
                onSelect={handleBoardMove}
                onCancel={() => setPromotion(null)}
            />

            <NewGameModal
                open={newGameOpen}
                levels={liveState.levels}
                defaultLevel={liveState.game.level_key}
                busy={sessionBusy}
                onClose={() => setNewGameOpen(false)}
                onConfirm={(color, level) => {
                    wrapLiveMutation(() => {
                        newGame(color, level);
                        setNewGameOpen(false);
                    });
                }}
            />

            <SavedGamesDrawer
                open={gamesOpen}
                games={savedGames}
                loading={gamesLoading}
                onClose={() => setGamesOpen(false)}
                onLoad={(id) => {
                    wrapLiveMutation(() => {
                        loadGame(id);
                        setGamesOpen(false);
                    });
                }}
            />
        </div>
    );
}