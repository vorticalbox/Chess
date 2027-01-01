import type { PlanStopReason } from '@/hooks/usePlanMode';

export type PlanningBannerProps = {
    stopReason: PlanStopReason | null;
    termination?: string;
};

function stopCopy(stopReason: PlanStopReason, termination: string): string {
    if (stopReason === 'eight_plies') {
        return 'Plan reached 8 plies — Undo, Done, or Cancel.';
    }
    const term = termination || 'game over';
    return `Planning board is over (${term}) — Undo, Done, or Cancel.`;
}

export default function PlanningBanner({ stopReason, termination = '' }: PlanningBannerProps) {
    return (
        <div
            data-testid="planning-banner"
            className="rounded-md border-2 border-dashed border-amber-400/80 bg-amber-500/10 px-3 py-2 text-center text-sm font-semibold tracking-wide text-amber-200"
        >
            PLANNING — NOT REAL GAME
            {stopReason ? (
                <p data-testid="plan-stop-reason" className="mt-1 text-xs font-normal text-amber-100/90">
                    {stopCopy(stopReason, termination)}
                </p>
            ) : null}
        </div>
    );
}