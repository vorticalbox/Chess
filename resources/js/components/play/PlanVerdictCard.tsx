import type { PlanCheckResponse } from '@/types/play';

export type PlanVerdictCardProps = {
    result: PlanCheckResponse;
    onShowMe?: (e?: { stopPropagation?: () => void }) => void;
};

export default function PlanVerdictCard({ result, onShowMe }: PlanVerdictCardProps) {
    const showMeVisible =
        result.break_ply !== null &&
        result.break_ply !== undefined &&
        (result.show_me.refutation_frames.length > 0 || result.show_me.plan_frames.length > 0);

    return (
        <article
            data-testid="plan-verdict-card"
            className="mb-3 rounded-lg border border-slate-700 bg-slate-900/90 p-4 text-slate-100"
        >
            <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-400">Plan verdict</h2>
            <p className="mt-2 text-sm text-slate-200">{result.summary}</p>
            {result.move_verdicts.length > 0 ? (
                <ul className="mt-3 list-inside list-disc space-y-1 text-sm text-slate-300" data-testid="plan-move-verdicts">
                    {result.move_verdicts.map((line, i) => (
                        <li key={`${i}-${line.slice(0, 24)}`}>{line}</li>
                    ))}
                </ul>
            ) : null}
            {showMeVisible && onShowMe ? (
                <button
                    type="button"
                    data-testid="plan-show-me"
                    className="mt-4 rounded-md border border-sky-600 bg-sky-900/40 px-3 py-1.5 text-sm text-sky-100 hover:bg-sky-900/60"
                    onClick={(e) => {
                        e.stopPropagation();
                        onShowMe?.(e);
                    }}
                >
                    Show me
                </button>
            ) : null}
        </article>
    );
}