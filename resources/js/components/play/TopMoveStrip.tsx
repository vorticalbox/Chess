import ForkBreadcrumbStrip from '@/components/play/ForkBreadcrumbStrip';
import { forksAtPly, plyHasSavedPlan } from '@/lib/forkStrip';
import type { GameBranch, HistoryFrame, PlanBranch } from '@/types/play';

export type TopMoveStripProps = {
    history: HistoryFrame[];
    activePly: number | null;
    livePly: number;
    activeBranchId: string;
    branches: GameBranch[];
    forkPly?: number;
    plans: PlanBranch[];
    onSelectPly: (ply: number, anchor: HTMLElement, parentBranchId: string) => void;
    onBackToLive: () => void;
    onReturnToMainline?: () => void;
    onSwitchBranch?: (branchId: string) => void;
};

type MoveToken = {
    ply: number;
    san: string;
    parentBranchId: string;
    forkCount: number;
};

function buildTokens(history: HistoryFrame[], branches: GameBranch[]): MoveToken[] {
    const tokens: MoveToken[] = [];
    for (let ply = 1; ply < history.length; ply++) {
        const frame = history[ply];
        if (!frame.san) {
            continue;
        }
        const parentBranchId = frame.branch_id ?? 'main';
        tokens.push({
            ply,
            san: frame.san,
            parentBranchId,
            forkCount: forksAtPly(branches, parentBranchId, ply).length,
        });
    }
    return tokens;
}

function buildRows(tokens: MoveToken[]): { moveNumber: number; white?: MoveToken; black?: MoveToken }[] {
    const rows: { moveNumber: number; white?: MoveToken; black?: MoveToken }[] = [];
    for (const token of tokens) {
        const moveNumber = Math.ceil(token.ply / 2);
        let row = rows.find((r) => r.moveNumber === moveNumber);
        if (!row) {
            row = { moveNumber };
            rows.push(row);
        }
        if (token.ply % 2 === 1) {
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
    branches,
    forkPly = 0,
    plans,
    onSelectPly,
    onBackToLive,
    onReturnToMainline,
    onSwitchBranch,
}: TopMoveStripProps) {
    const activeBranch = branches.find((b) => b.id === activeBranchId);
    const activeBranchLabel = activeBranch?.label ?? 'Fork';

    if (activeBranchId !== 'main') {
        return (
            <ForkBreadcrumbStrip
                history={history}
                forkPly={forkPly}
                activeBranchId={activeBranchId}
                activeBranchLabel={activeBranchLabel}
                branches={branches}
                plans={plans}
                activePly={activePly}
                livePly={livePly}
                onSelectPly={onSelectPly}
                onBackToLive={onBackToLive}
                onReturnToMainline={() => onReturnToMainline?.()}
                onSwitchBranch={(id) => onSwitchBranch?.(id)}
            />
        );
    }

    const tokens = buildTokens(history, branches);
    const rows = buildRows(tokens);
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
                        forkCount={forksAtPly(branches, 'main', 0).length}
                        showSavedPlanDot={plyHasSavedPlan(plans, activeBranchId, 0)}
                        onClick={(anchor) => onSelectPly(0, anchor, 'main')}
                    />
                    {rows.map((row) => (
                        <span key={row.moveNumber} className="inline-flex items-center gap-1 text-sm text-slate-300">
                            <span className="text-slate-500">{row.moveNumber}.</span>
                            {row.white ? (
                                <MovePill
                                    token={row.white}
                                    active={activePly === row.white.ply}
                                    showSavedPlanDot={plyHasSavedPlan(
                                        plans,
                                        row.white.parentBranchId,
                                        row.white.ply,
                                    )}
                                    onClick={(anchor) =>
                                        onSelectPly(row.white!.ply, anchor, row.white!.parentBranchId)
                                    }
                                />
                            ) : null}
                            {row.black ? (
                                <MovePill
                                    token={row.black}
                                    active={activePly === row.black.ply}
                                    showSavedPlanDot={plyHasSavedPlan(
                                        plans,
                                        row.black.parentBranchId,
                                        row.black.ply,
                                    )}
                                    onClick={(anchor) =>
                                        onSelectPly(row.black!.ply, anchor, row.black!.parentBranchId)
                                    }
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
    forkCount,
    showSavedPlanDot,
    onClick,
}: {
    active: boolean;
    forkCount: number;
    showSavedPlanDot: boolean;
    onClick: (anchor: HTMLElement) => void;
}) {
    return (
        <button
            type="button"
            data-testid="move-ply-0"
            data-parent-branch="main"
            title="Start position"
            className={`relative shrink-0 rounded px-1.5 py-0.5 text-xs ${
                active
                    ? 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/50'
                    : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
            }`}
            onClick={(event) => onClick(event.currentTarget)}
        >
            Start
            <ForkCountBadge count={forkCount} ply={0} />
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
            data-parent-branch={token.parentBranchId}
            className={`relative rounded px-1.5 py-0.5 font-mono text-xs ${
                active
                    ? 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/50'
                    : 'text-slate-200 hover:bg-slate-800'
            }`}
            onClick={(event) => onClick(event.currentTarget)}
        >
            {token.san}
            <ForkCountBadge count={token.forkCount} ply={token.ply} />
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

function ForkCountBadge({ count, ply }: { count: number; ply: number }) {
    if (count <= 0) {
        return null;
    }
    return (
        <span
            data-testid={`fork-count-${ply}`}
            className="ml-1 inline text-[10px] font-medium text-indigo-300"
            aria-label={`${count} fork${count === 1 ? '' : 's'} at ply ${ply}`}
        >
            ⑂ {count}
        </span>
    );
}