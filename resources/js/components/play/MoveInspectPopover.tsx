import SavedPlanCard, { planBranchToCheckResponse } from '@/components/play/SavedPlanCard';
import type { PlanBranch } from '@/types/play';
import { useLayoutEffect, useRef, useState } from 'react';

export type MoveInspectPopoverProps = {
    open: boolean;
    anchorEl: HTMLElement | null;
    ply: number;
    plans: PlanBranch[];
    selectedPlanId: string | null;
    onSelectPlan: (planId: string) => void;
    onShowMe: (plan: PlanBranch) => void;
    onBackToList: () => void;
    onBackToLive: () => void;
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
    plans,
    selectedPlanId,
    onSelectPlan,
    onShowMe,
    onBackToList,
    onBackToLive,
}: MoveInspectPopoverProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const [position, setPosition] = useState<{ top: number; left: number } | null>(null);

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

    if (!open || !anchorEl || plans.length === 0) {
        return null;
    }

    const selected = selectedPlanId ? plans.find((p) => p.id === selectedPlanId) : null;

    return (
        <div
            ref={panelRef}
            role="dialog"
            aria-label={`Saved plans at ply ${ply}`}
            data-testid="move-inspect-popover"
            data-inspect-ply={ply}
            className="fixed z-50 w-[min(20rem,calc(100vw-1rem))] rounded-lg border border-slate-700 bg-slate-900 p-3 shadow-xl"
            style={
                position
                    ? { top: position.top, left: position.left }
                    : { visibility: 'hidden' as const }
            }
        >
            <div className="mb-2 flex items-center justify-between gap-2">
                <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-400">
                    Saved plans · ply {ply}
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

            {selected ? (
                <SavedPlanCard plan={selected} onShowMe={(plan) => onShowMe(plan)} />
            ) : (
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
            )}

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