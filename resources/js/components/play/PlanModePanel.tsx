export type PlanModePanelProps = {
    note: string;
    plyCount: number;
    busy: boolean;
    onNoteChange: (value: string) => void;
    onUndo: () => void;
    onDone: () => void;
    onCancel: () => void;
};

export default function PlanModePanel({
    note,
    plyCount,
    busy,
    onNoteChange,
    onUndo,
    onDone,
    onCancel,
}: PlanModePanelProps) {
    const doneEnabled = plyCount >= 1 && !busy;

    return (
        <div
            data-testid="plan-mode-panel"
            data-busy={busy ? 'true' : 'false'}
            className="flex flex-col gap-2 rounded-md border border-amber-500/40 bg-slate-900/80 p-3"
        >
            <label className="text-xs text-slate-300" htmlFor="plan-note">
                What are you trying to do?
            </label>
            <textarea
                id="plan-note"
                data-testid="plan-note"
                className="min-h-[72px] resize-y rounded border border-slate-700 bg-slate-950 px-2 py-1.5 text-sm text-slate-100"
                value={note}
                disabled={busy}
                onChange={(e) => onNoteChange(e.target.value)}
            />
            <div className="flex flex-wrap gap-2">
                <PlanButton testId="plan-undo" label="Undo" disabled={busy || plyCount === 0} onClick={onUndo} />
                <PlanButton testId="plan-done" label="Done" disabled={!doneEnabled} onClick={onDone} />
                <PlanButton testId="plan-cancel" label="Cancel" disabled={false} onClick={onCancel} />
            </div>
        </div>
    );
}

function PlanButton({
    testId,
    label,
    disabled,
    onClick,
}: {
    testId: string;
    label: string;
    disabled: boolean;
    onClick: () => void;
}) {
    return (
        <button
            type="button"
            data-testid={testId}
            className="rounded-md border border-amber-600/50 bg-amber-900/30 px-3 py-1.5 text-sm text-amber-50 hover:bg-amber-900/50 disabled:cursor-not-allowed disabled:opacity-40"
            disabled={disabled}
            onClick={onClick}
        >
            {label}
        </button>
    );
}