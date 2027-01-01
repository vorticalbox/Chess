import SavedPlanCard, { planBranchToCheckResponse } from '@/components/play/SavedPlanCard';
import { forksAtPly } from '@/lib/forkStrip';
import type { GameBranch, PlanBranch } from '@/types/play';
import { useLayoutEffect, useRef, useState } from 'react';

export type MoveInspectPopoverProps = {
    open: boolean;
    anchorEl: HTMLElement | null;
    ply: number;
    parentBranchId: string;
    branches: GameBranch[];
    plans: PlanBranch[];
    selectedPlanId: string | null;
    forkBusy?: boolean;
    onSelectPlan: (planId: string) => void;
    onShowMe: (plan: PlanBranch) => void;
    onBackToList: () => void;
    onBackToLive: () => void;
    onForkFromHere: (label: string) => void | Promise<boolean>;
    onSwitchToFork: (branchId: string) => void;
    onDeleteFork: (branchId: string) => void;
};

function verdictBadge(plan: PlanBranch): string {
    if (plan.holds !== 0) {
        return 'Holds';
    }
    const breakPly = plan.break_ply;
    if (breakPly !== null && breakPly !== undefined) {
        return `Breaks at ply ${breakPly}`;
    }
    const parsed = planBranchToCheckResponse(plan);
    if (parsed?.break_ply !== null && parsed?.break_ply !== undefined) {
        return `Breaks at ply ${parsed.break_ply}`;
    }
    return 'Breaks';
}

function noteSnippet(note: string, max = 48): string {
    const trimmed = note.trim();
    if (!trimmed) {
        return 'No note';
    }
    if (trimmed.length <= max) {
        return trimmed;
    }
    return `${trimmed.slice(0, max - 1)}…`;
}

export default function MoveInspectPopover({
    open,
    anchorEl,
    ply,
    parentBranchId,
    branches,
    plans,
    selectedPlanId,
    forkBusy,
    onSelectPlan,
    onShowMe,
    onBackToList,
    onBackToLive,
    onForkFromHere,
    onSwitchToFork,
    onDeleteFork,
}: MoveInspectPopoverProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const [position, setPosition] = useState<{ top: number; left: number } | null>(null);
    const [forkLabel, setForkLabel] = useState('');

    useLayoutEffect(() => {
        if (!open || !anchorEl) {
            setPosition(null);
            return;
        }
        const rect = anchorEl.getBoundingClientRect();
        const panelWidth = 320;
        const left = Math.min(Math.max(8, rect.left), window.innerWidth - panelWidth - 8);
        setPosition({ top: rect.bottom + 6, left });
    }, [anchorEl, open, ply, plans.length, selectedPlanId]);

    if (!open || !anchorEl) {
        return null;
    }

    const selected = selectedPlanId ? plans.find((p) => p.id === selectedPlanId) : null;
    const forksHere = forksAtPly(branches, parentBranchId, ply);

    return (
        <div
            ref={panelRef}
            role="dialog"
            aria-label={`Move and fork at ply ${ply}`}
            data-testid="move-inspect-popover"
            data-inspect-ply={ply}
            data-parent-branch-id={parentBranchId}
            className="fixed z-50 w-[min(20rem,calc(100vw-1rem))] rounded-lg border border-slate-700 bg-slate-900 p-3 shadow-xl"
            style={
                position
                    ? { top: position.top, left: position.left }
                    : { visibility: 'hidden' as const }
            }
        >
            <div className="mb-2 flex items-center justify-between gap-2">
                <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-400">
                    Move &amp; fork · ply {ply}
                </h3>
                {selected ? (
                    <button
                        type="button"
                        className="text-xs text-sky-300 hover:text-sky-200"
                        data-testid="saved-plan-back-to-list"
                        onClick={onBackToList}
                    >
                        ← All plans
                    </button>
                ) : null}
            </div>

            <section className="mb-3 space-y-2" aria-label="Fork actions">
                <label className="block text-xs text-slate-500" htmlFor="fork-label-input">
                    Optional label
                </label>
                <input
                    id="fork-label-input"
                    data-testid="fork-label-input"
                    type="text"
                    placeholder="Try Na5"
                    value={forkLabel}
                    maxLength={80}
                    className="w-full rounded border border-slate-700 bg-slate-800 px-2 py-1.5 text-sm text-slate-100"
                    onChange={(event) => setForkLabel(event.target.value)}
                />
                <button
                    type="button"
                    data-testid="fork-from-here"
                    disabled={forkBusy}
                    className="w-full rounded-md border border-indigo-500/50 bg-indigo-500/15 px-3 py-1.5 text-sm font-medium text-indigo-100 hover:bg-indigo-500/25 disabled:opacity-50"
                    onClick={() => {
                        void (async () => {
                            const result = await onForkFromHere(forkLabel.trim());
                            if (result === true) {
                                setForkLabel('');
                            }
                        })();
                    }}
                >
                    Fork from here
                </button>
                {forksHere.length > 0 ? (
                    <ul className="space-y-1" data-testid="existing-forks-list">
                        {forksHere.map((fork) => (
                            <li key={fork.id} className="flex items-center gap-1">
                                <button
                                    type="button"
                                    data-testid={`existing-fork-${fork.id}`}
                                    className="min-w-0 flex-1 rounded-md border border-indigo-500/30 bg-indigo-500/10 px-2 py-1 text-left text-xs text-indigo-100 hover:bg-indigo-500/20"
                                    onClick={() => onSwitchToFork(fork.id)}
                                >
                                    <span className="text-indigo-300" aria-hidden>
                                        ⑂{' '}
                                    </span>
                                    {fork.label}
                                </button>
                                <button
                                    type="button"
                                    data-testid={`delete-fork-${fork.id}`}
                                    aria-label={`Delete fork ${fork.label}`}
                                    className="shrink-0 rounded px-2 py-1 text-sm text-slate-400 hover:bg-rose-500/20 hover:text-rose-300"
                                    disabled={forkBusy}
                                    onClick={() => onDeleteFork(fork.id)}
                                >
                                    ×
                                </button>
                            </li>
                        ))}
                    </ul>
                ) : null}
            </section>

            {selected ? (
                <SavedPlanCard plan={selected} onShowMe={(plan) => onShowMe(plan)} />
            ) : plans.length > 0 ? (
                <ul className="space-y-2" data-testid="saved-plan-list">
                    {plans.map((plan) => (
                        <li key={plan.id}>
                            <button
                                type="button"
                                data-testid={`saved-plan-item-${plan.id}`}
                                className="w-full rounded-md border border-slate-700 bg-slate-800/80 px-3 py-2 text-left hover:border-amber-500/40"
                                onClick={() => onSelectPlan(plan.id)}
                            >
                                <span
                                    className="inline-block rounded-full bg-amber-500/20 px-2 py-0.5 text-[10px] font-medium uppercase text-amber-200"
                                    data-testid={`saved-plan-badge-${plan.id}`}
                                >
                                    {verdictBadge(plan)}
                                </span>
                                <p className="mt-1 text-sm text-slate-200">{noteSnippet(plan.note)}</p>
                            </button>
                        </li>
                    ))}
                </ul>
            ) : null}

            <button
                type="button"
                data-testid="popover-back-to-live"
                className="mt-3 w-full rounded-md border border-sky-500/40 bg-sky-500/10 px-3 py-1.5 text-sm text-sky-200 hover:bg-sky-500/20"
                onClick={onBackToLive}
            >
                Back to live
            </button>
        </div>
    );
}