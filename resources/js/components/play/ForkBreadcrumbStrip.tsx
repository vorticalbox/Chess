import { forksAtPly, nonMainBranches, plyHasSavedPlan } from '@/lib/forkStrip';
import type { GameBranch, HistoryFrame, PlanBranch } from '@/types/play';

export type ForkBreadcrumbStripProps = {
    history: HistoryFrame[];
    forkPly: number;
    activeBranchId: string;
    activeBranchLabel: string;
    branches: GameBranch[];
    plans: PlanBranch[];
    activePly: number | null;
    livePly: number;
    onSelectPly: (ply: number, anchor: HTMLElement, parentBranchId: string) => void;
    onBackToLive: () => void;
    onReturnToMainline: () => void;
    onSwitchBranch: (branchId: string) => void;
};

type MoveToken = {
    ply: number;
    san: string;
    muted: boolean;
    parentBranchId: string;
    forkCount: number;
};

function tokenForPly(
    history: HistoryFrame[],
    branches: GameBranch[],
    ply: number,
    forkPly: number,
    activeBranchId: string,
): MoveToken | null {
    const frame = history[ply];
    if (!frame?.san) {
        return null;
    }
    const muted = ply <= forkPly || frame.role === 'prefix';
    const parentBranchId = frame.branch_id ?? (muted ? 'main' : activeBranchId);
    return {
        ply,
        san: frame.san,
        muted,
        parentBranchId,
        forkCount: forksAtPly(branches, parentBranchId, ply).length,
    };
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

function ForkTrail({
    label,
    branchId,
    otherForks,
    onSwitch,
    onReturnToMainline,
}: {
    label: string;
    branchId: string;
    otherForks: GameBranch[];
    onSwitch: (branchId: string) => void;
    onReturnToMainline: () => void;
}) {
    return (
        <span className="inline-flex flex-wrap items-center gap-1.5 py-0.5">
            <BreadcrumbDivider />
            <span className="inline-flex items-center gap-1" data-testid="fork-breadcrumb-chip">
                <span className="text-indigo-400" aria-hidden>
                    ⑂
                </span>
                <select
                    data-testid="fork-branch-switcher"
                    aria-label="Active fork"
                    className="max-w-[10rem] truncate rounded border border-indigo-500/40 bg-indigo-500/10 px-2 py-0.5 text-xs text-indigo-100"
                    value={branchId}
                    onChange={(event) => {
                        const next = event.target.value;
                        if (next !== branchId) {
                            onSwitch(next);
                        }
                    }}
                >
                    <option value={branchId}>{label}</option>
                    {otherForks.map((b) => (
                        <option key={b.id} value={b.id}>
                            {b.label}
                        </option>
                    ))}
                </select>
            </span>
            <button
                type="button"
                data-testid="return-to-mainline"
                className="shrink-0 rounded-full border border-indigo-400/50 bg-indigo-500/20 px-2.5 py-0.5 text-[11px] font-medium text-indigo-100 hover:bg-indigo-500/30"
                onClick={onReturnToMainline}
            >
                Return to Mainline
            </button>
            <BreadcrumbDivider />
        </span>
    );
}

function BreadcrumbDivider() {
    return (
        <span aria-hidden className="px-0.5 text-slate-600">
            ▸
        </span>
    );
}

export default function ForkBreadcrumbStrip({
    history,
    forkPly,
    activeBranchId,
    activeBranchLabel,
    branches,
    plans,
    activePly,
    livePly,
    onSelectPly,
    onBackToLive,
    onReturnToMainline,
    onSwitchBranch,
}: ForkBreadcrumbStripProps) {
    const previewing = activePly !== null && activePly !== livePly;
    const otherForks = nonMainBranches(branches).filter((b) => b.id !== activeBranchId);

    const prefixTokens: MoveToken[] = [];
    const liveTokens: MoveToken[] = [];
    for (let ply = 1; ply < history.length; ply++) {
        const token = tokenForPly(history, branches, ply, forkPly, activeBranchId);
        if (!token) {
            continue;
        }
        if (ply <= forkPly) {
            prefixTokens.push(token);
        } else {
            liveTokens.push(token);
        }
    }

    const prefixRows = buildRows(prefixTokens);
    const liveRows = buildRows(liveTokens);

    const trail = (
        <ForkTrail
            label={activeBranchLabel}
            branchId={activeBranchId}
            otherForks={otherForks}
            onSwitch={onSwitchBranch}
            onReturnToMainline={onReturnToMainline}
        />
    );

    return (
        <div className="border-b border-slate-800 bg-slate-900/80 px-3 py-2" data-testid="fork-breadcrumb-strip">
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
                        muted
                        forkCount={forksAtPly(branches, 'main', 0).length}
                        showSavedPlanDot={plyHasSavedPlan(plans, 'main', 0)}
                        onClick={(anchor) => onSelectPly(0, anchor, 'main')}
                    />
                    {prefixRows.map((row) => (
                        <RowPills
                            key={`prefix-${row.moveNumber}`}
                            row={row}
                            plans={plans}
                            activePly={activePly}
                            onSelectPly={onSelectPly}
                        />
                    ))}
                    {trail}
                    {liveRows.map((row) => (
                        <RowPills
                            key={`live-${row.moveNumber}`}
                            row={row}
                            plans={plans}
                            activePly={activePly}
                            onSelectPly={onSelectPly}
                        />
                    ))}
                </div>
            </div>
        </div>
    );
}

function RowPills({
    row,
    plans,
    activePly,
    onSelectPly,
}: {
    row: { moveNumber: number; white?: MoveToken; black?: MoveToken };
    plans: PlanBranch[];
    activePly: number | null;
    onSelectPly: ForkBreadcrumbStripProps['onSelectPly'];
}) {
    return (
        <span className="inline-flex items-center gap-1 text-sm text-slate-300">
            <span className="text-slate-500">{row.moveNumber}.</span>
            {row.white ? (
                <MovePill
                    token={row.white}
                    active={activePly === row.white.ply}
                    plans={plans}
                    onClick={(anchor) => onSelectPly(row.white!.ply, anchor, row.white!.parentBranchId)}
                />
            ) : null}
            {row.black ? (
                <MovePill
                    token={row.black}
                    active={activePly === row.black.ply}
                    plans={plans}
                    onClick={(anchor) => onSelectPly(row.black!.ply, anchor, row.black!.parentBranchId)}
                />
            ) : null}
        </span>
    );
}

function StartPill({
    active,
    muted,
    forkCount,
    showSavedPlanDot,
    onClick,
}: {
    active: boolean;
    muted: boolean;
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
            className={pillClass(active, muted)}
            onClick={(event) => onClick(event.currentTarget)}
        >
            Start
            <ForkCountBadge count={forkCount} ply={0} />
            {showSavedPlanDot ? <SavedPlanDot ply={0} /> : null}
        </button>
    );
}

function MovePill({
    token,
    active,
    plans,
    onClick,
}: {
    token: MoveToken;
    active: boolean;
    plans: PlanBranch[];
    onClick: (anchor: HTMLElement) => void;
}) {
    const showSavedPlanDot = plyHasSavedPlan(plans, token.parentBranchId, token.ply);
    return (
        <button
            type="button"
            data-testid={`move-ply-${token.ply}`}
            data-parent-branch={token.parentBranchId}
            className={pillClass(active, token.muted)}
            onClick={(event) => onClick(event.currentTarget)}
        >
            {token.san}
            <ForkCountBadge count={token.forkCount} ply={token.ply} />
            {showSavedPlanDot ? <SavedPlanDot ply={token.ply} /> : null}
        </button>
    );
}

function pillClass(active: boolean, muted: boolean): string {
    const base = 'relative shrink-0 rounded px-1.5 py-0.5 font-mono text-xs ';
    if (active) {
        return `${base} bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/50`;
    }
    if (muted) {
        return `${base} text-slate-500 hover:bg-slate-800/80 hover:text-slate-400`;
    }
    return `${base} text-slate-200 hover:bg-slate-800`;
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

function SavedPlanDot({ ply }: { ply: number }) {
    return (
        <span
            aria-hidden
            data-testid={`saved-plan-dot-${ply}`}
            className="absolute -right-0.5 -top-0.5 h-1.5 w-1.5 rounded-full bg-amber-400 ring-1 ring-slate-900"
        />
    );
}