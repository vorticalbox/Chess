import type { HistoryFrame, PlanBranch } from '@/types/play';

export type TopMoveStripProps = {
    history: HistoryFrame[];
    activePly: number | null;
    livePly: number;
    activeBranchId: string;
    plans: PlanBranch[];
    onSelectPly: (ply: number, anchor: HTMLElement) => void;
    onBackToLive: () => void;
};

function plyHasSavedPlan(plans: PlanBranch[], activeBranchId: string, ply: number): boolean {
    return plans.some((p) => p.ply_index === ply && p.branch_id === activeBranchId);
}

type MoveToken = {
    ply: number;
    san: string;
};

function buildTokens(history: HistoryFrame[]): { moveNumber: number; white?: MoveToken; black?: MoveToken }[] {
    const rows: { moveNumber: number; white?: MoveToken; black?: MoveToken }[] = [];
    for (let ply = 1; ply < history.length; ply++) {
        const frame = history[ply];
        if (!frame.san) {
            continue;
        }
        const moveNumber = Math.ceil(ply / 2);
        let row = rows.find((r) => r.moveNumber === moveNumber);
        if (!row) {
            row = { moveNumber };
            rows.push(row);
        }
        const token = { ply, san: frame.san };
        if (ply % 2 === 1) {
            row.white = token;
        } else {
            row.black = token;
        }
    }
    return rows;
}

export default function TopMoveStrip({
    history,
    activePly,
    livePly,
    activeBranchId,
    plans,
    onSelectPly,
    onBackToLive,
}: TopMoveStripProps) {
    const tokens = buildTokens(history);
    const previewing = activePly !== null && activePly !== livePly;

    return (
        <div className="border-b border-slate-800 bg-slate-900/80 px-3 py-2">
            <div className="flex items-center gap-3 overflow-x-auto">
                {previewing ? (
                    <button
                        type="button"
                        data-testid="back-to-live"
                        className="shrink-0 rounded-full border border-sky-500/40 bg-sky-500/10 px-3 py-1 text-xs text-sky-300 hover:bg-sky-500/20"
                        onClick={onBackToLive}
                    >
                        Back to live
                    </button>
                ) : null}
                <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                    <StartPill
                        active={activePly === 0}
                        showSavedPlanDot={plyHasSavedPlan(plans, activeBranchId, 0)}
                        onClick={(anchor) => onSelectPly(0, anchor)}
                    />
                    {tokens.map((row) => (
                        <span key={row.moveNumber} className="inline-flex items-center gap-1 text-sm text-slate-300">
                            <span className="text-slate-500">{row.moveNumber}.</span>
                            {row.white ? (
                                <MovePill
                                    token={row.white}
                                    active={activePly === row.white.ply}
                                    showSavedPlanDot={plyHasSavedPlan(plans, activeBranchId, row.white.ply)}
                                    onClick={(anchor) => onSelectPly(row.white!.ply, anchor)}
                                />
                            ) : null}
                            {row.black ? (
                                <MovePill
                                    token={row.black}
                                    active={activePly === row.black.ply}
                                    showSavedPlanDot={plyHasSavedPlan(plans, activeBranchId, row.black.ply)}
                                    onClick={(anchor) => onSelectPly(row.black!.ply, anchor)}
                                />
                            ) : null}
                        </span>
                    ))}
                </div>
            </div>
        </div>
    );
}

function StartPill({
    active,
    showSavedPlanDot,
    onClick,
}: {
    active: boolean;
    showSavedPlanDot: boolean;
    onClick: (anchor: HTMLElement) => void;
}) {
    return (
        <button
            type="button"
            data-testid="move-ply-0"
            title="Start position"
            className={`relative shrink-0 rounded px-1.5 py-0.5 text-xs ${
                active
                    ? 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/50'
                    : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            }`}
            onClick={(event) => onClick(event.currentTarget)}
        >
            Start
            {showSavedPlanDot ? (
                <span
                    aria-hidden
                    data-testid="saved-plan-dot-0"
                    className="absolute -right-0.5 -top-0.5 h-1.5 w-1.5 rounded-full bg-amber-400 ring-1 ring-slate-900"
                />
            ) : null}
        </button>
    );
}

function MovePill({
    token,
    active,
    showSavedPlanDot,
    onClick,
}: {
    token: MoveToken;
    active: boolean;
    showSavedPlanDot: boolean;
    onClick: (anchor: HTMLElement) => void;
}) {
    return (
        <button
            type="button"
            data-testid={`move-ply-${token.ply}`}
            className={`relative rounded px-1.5 py-0.5 font-mono text-xs ${
                active
                    ? 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/50'
                    : 'text-slate-200 hover:bg-slate-800'
            }`}
            onClick={(event) => onClick(event.currentTarget)}
        >
            {token.san}
            {showSavedPlanDot ? (
                <span
                    aria-hidden
                    data-testid={`saved-plan-dot-${token.ply}`}
                    className="absolute -right-0.5 -top-0.5 h-1.5 w-1.5 rounded-full bg-amber-400 ring-1 ring-slate-900"
                />
            ) : null}
        </button>
    );
}