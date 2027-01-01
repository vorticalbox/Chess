import PgnActions from '@/components/play/PgnActions';

export type PlayControlsProps = {
    undoEnabled: boolean;
    canOfferDraw: boolean;
    gameActive: boolean;
    busy?: boolean;
    planEnabled?: boolean;
    planningActive?: boolean;
    hintDisabled?: boolean;
    onPlan?: () => void;
    onHint?: () => void;
    onUndo: () => void;
    onFlip: () => void;
    onResign: () => void;
    onDraw: () => void;
    onNewGame: () => void;
    onCopyPgn: () => void | Promise<void>;
    onDownloadPgn: () => void | Promise<void>;
};

export default function PlayControls({
    undoEnabled,
    canOfferDraw,
    gameActive,
    busy,
    planEnabled,
    planningActive,
    hintDisabled,
    onPlan,
    onHint,
    onUndo,
    onFlip,
    onResign,
    onDraw,
    onNewGame,
    onCopyPgn,
    onDownloadPgn,
}: PlayControlsProps) {
    const disabled = busy || !gameActive;

    return (
        <div data-testid="play-controls" className="flex flex-wrap items-center gap-2">
            <ControlButton
                testId="control-plan"
                label="Plan"
                disabled={busy || !planEnabled || planningActive}
                onClick={() => onPlan?.()}
            />
            <ControlButton
                testId="control-hint"
                label="Hint"
                disabled={Boolean(hintDisabled)}
                onClick={() => onHint?.()}
            />
            <ControlButton
                testId="control-undo"
                label="Undo"
                disabled={busy || !undoEnabled}
                onClick={onUndo}
            />
            <ControlButton testId="control-flip" label="Flip" disabled={busy} onClick={onFlip} />
            <ControlButton testId="control-resign" label="Resign" disabled={disabled} onClick={onResign} />
            <ControlButton
                testId="control-draw"
                label="Draw"
                disabled={busy || !gameActive || !canOfferDraw}
                onClick={onDraw}
            />
            <ControlButton testId="control-new" label="New" disabled={busy} onClick={onNewGame} />
            <PgnActions disabled={busy} onCopy={onCopyPgn} onDownload={onDownloadPgn} />
        </div>
    );
}

function ControlButton({
    testId,
    label,
    disabled,
    onClick,
}: {
    testId: string;
    label: string;
    disabled?: boolean;
    onClick: () => void;
}) {
    return (
        <button
            type="button"
            data-testid={testId}
            className="rounded-md border border-slate-700 bg-slate-900 px-3 py-1.5 text-sm text-slate-100 hover:border-slate-600 hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-40"
            disabled={disabled}
            onClick={onClick}
        >
            {label}
        </button>
    );
}