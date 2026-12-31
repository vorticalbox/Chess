import CapturedPieces from '@/components/play/CapturedPieces';
import ChessBoard from '@/components/play/ChessBoard';
import CoachFeed from '@/components/play/CoachFeed';
import EvalBar from '@/components/play/EvalBar';
import NewGameModal from '@/components/play/NewGameModal';
import PlayControls from '@/components/play/PlayControls';
import PlayHeader from '@/components/play/PlayHeader';
import PromotionPicker from '@/components/play/PromotionPicker';
import SavedGamesDrawer from '@/components/play/SavedGamesDrawer';
import TopMoveStrip from '@/components/play/TopMoveStrip';
import { useBoardShortcuts } from '@/hooks/useBoardShortcuts';
import { usePlaySession } from '@/hooks/usePlaySession';
import { createAudioCuePlayer } from '@/lib/audioCues';
import { defaultOrientation, type BoardOrientation } from '@/lib/boardCoords';
import { materialForView } from '@/lib/playPreview';
import type { LegalMoveOption, PlayStatus, SavedGameListItem } from '@/types/play';
import { useCallback, useMemo, useRef, useState } from 'react';

export default function Play(initial: PlayStatus) {
    const audioRef = useRef(createAudioCuePlayer());
    const [newGameOpen, setNewGameOpen] = useState(false);
    const [gamesOpen, setGamesOpen] = useState(false);
    const [savedGames, setSavedGames] = useState<SavedGameListItem[]>([]);
    const [gamesLoading, setGamesLoading] = useState(false);
    const [promotion, setPromotion] = useState<{
        from: string;
        to: string;
        options: LegalMoveOption[];
    } | null>(null);

    const {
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
    } = usePlaySession({ initial });

    const livePly = Math.max(0, liveState.history.length - 1);
    const displayMaterial = materialForView(liveState.material, liveState.history, previewPly);
    const gameActive = liveState.status === 'active';
    const boardDisabled = busy || !gameActive || previewState !== null;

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

    const handleMove = useCallback(
        (uci: string) => {
            setPromotion(null);
            submitMove(uci);
            if (!audioMuted) {
                audioRef.current.play('move');
            }
        },
        [audioMuted, submitMove],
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
            onPrev: () => stepPreview(-1),
            onNext: () => stepPreview(1),
            onHome: () => setPreviewPly(0),
            onEnd: () => clearPreview(),
            onEscape: () => {
                clearPreview();
                setPromotion(null);
                setNewGameOpen(false);
                setGamesOpen(false);
            },
        },
        true,
    );

    return (
        <div className="min-h-screen bg-[var(--play-canvas,#0b1120)] text-slate-100">
            <PlayHeader
                status={liveState}
                busy={busy}
                evalVisible={evalVisible}
                audioMuted={audioMuted}
                onLevelChange={changeLevel}
                onModelChange={changeModel}
                onToggleEval={() => setEvalVisible(!evalVisible)}
                onToggleAudio={() => setAudioMuted(!audioMuted)}
                onOpenGames={openGamesDrawer}
            />

            <TopMoveStrip
                history={liveState.history}
                activePly={previewPly ?? livePly}
                livePly={livePly}
                onSelectPly={(ply) => setPreviewPly(ply)}
                onBackToLive={clearPreview}
            />

            {error ? (
                <p className="bg-amber-500/10 px-4 py-2 text-center text-sm text-amber-300" role="alert">
                    {error}
                </p>
            ) : null}

            <div className="mx-auto grid max-w-7xl gap-4 p-4 lg:grid-cols-[minmax(0,1fr)_minmax(280px,360px)]">
                <section aria-label="Board zone" className="flex flex-col gap-2">
                    {previewState?.label ? (
                        <p className="text-center text-xs text-sky-300" data-testid="preview-pill">
                            {previewState.label} — Back to live
                        </p>
                    ) : null}
                    <CapturedPieces material={displayMaterial} humanColor={liveState.human_color} side="opponent" />
                    <div className="flex items-stretch justify-center gap-3">
                        <EvalBar boardEval={liveState.board_eval} visible={evalVisible} />
                        <ChessBoard
                            fen={liveState.fen}
                            legal_moves={previewState ? {} : liveState.legal_moves}
                            human_color={liveState.human_color}
                            orientation={orientation}
                            check_square={liveState.check_square}
                            last_move={liveState.last_move}
                            previewState={previewState}
                            disabled={boardDisabled}
                            size={520}
                            onMove={handleMove}
                            onPromotionRequired={(from, to, options) => setPromotion({ from, to, options })}
                        />
                    </div>
                    <CapturedPieces material={displayMaterial} humanColor={liveState.human_color} side="player" />
                    <PlayControls
                        undoEnabled={liveState.undo_enabled}
                        canOfferDraw={liveState.can_offer_draw}
                        gameActive={gameActive}
                        busy={busy}
                        onUndo={undo}
                        onFlip={handleFlip}
                        onResign={resign}
                        onDraw={draw}
                        onNewGame={() => setNewGameOpen(true)}
                        onCopyPgn={copyPgn}
                        onDownloadPgn={downloadPgn}
                    />
                </section>

                <section aria-label="Coach rail" className="min-h-[320px]">
                    <CoachFeed cards={liveState.coaching_cards} />
                </section>
            </div>

            <PromotionPicker
                open={Boolean(promotion)}
                from={promotion?.from ?? ''}
                to={promotion?.to ?? ''}
                options={promotion?.options ?? []}
                onSelect={handleMove}
                onCancel={() => setPromotion(null)}
            />

            <NewGameModal
                open={newGameOpen}
                levels={liveState.levels}
                defaultLevel={liveState.game.level_key}
                busy={busy}
                onClose={() => setNewGameOpen(false)}
                onConfirm={(color, level) => {
                    newGame(color, level);
                    setNewGameOpen(false);
                }}
            />

            <SavedGamesDrawer
                open={gamesOpen}
                games={savedGames}
                loading={gamesLoading}
                onClose={() => setGamesOpen(false)}
                onLoad={(id) => {
                    loadGame(id);
                    setGamesOpen(false);
                }}
            />
        </div>
    );
}