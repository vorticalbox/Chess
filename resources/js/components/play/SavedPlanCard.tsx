import PlanVerdictCard from '@/components/play/PlanVerdictCard';
import type { PlanBranch, PlanCheckResponse } from '@/types/play';

export function planBranchToCheckResponse(plan: PlanBranch): PlanCheckResponse | null {
    try {
        const parsed = JSON.parse(plan.result_json) as Partial<PlanCheckResponse>;
        const showMe = parsed.show_me ?? { plan_frames: [], refutation_frames: [] };
        return {
            plan_id: plan.id,
            anchor_ply: plan.ply_index,
            start_fen: plan.start_fen,
            human_color: parsed.human_color ?? 'white',
            note: plan.note || parsed.note || '',
            holds: plan.holds !== 0,
            break_ply: plan.break_ply ?? parsed.break_ply ?? null,
            break_kind: parsed.break_kind ?? null,
            opponent_had_better: parsed.opponent_had_better ?? false,
            summary: parsed.summary ?? '',
            plies: parsed.plies ?? [],
            move_verdicts: parsed.move_verdicts ?? [],
            show_me: {
                plan_frames: showMe.plan_frames ?? [],
                refutation_frames: showMe.refutation_frames ?? [],
            },
        };
    } catch {
        return null;
    }
}

export type SavedPlanCardProps = {
    plan: PlanBranch;
    onShowMe?: (plan: PlanBranch, result: PlanCheckResponse) => void;
};

export default function SavedPlanCard({ plan, onShowMe }: SavedPlanCardProps) {
    const result = planBranchToCheckResponse(plan);
    if (!result) {
        return (
            <p className="text-sm text-amber-300" data-testid="saved-plan-parse-error">
                Could not load saved plan.
            </p>
        );
    }

    return (
        <div data-testid={`saved-plan-card-${plan.id}`}>
            {result.note ? (
                <p className="mb-2 text-sm italic text-slate-400" data-testid="saved-plan-note">
                    {result.note}
                </p>
            ) : null}
            <PlanVerdictCard
                result={result}
                onShowMe={
                    onShowMe
                        ? () => {
                              onShowMe(plan, result);
                          }
                        : undefined
                }
            />
        </div>
    );
}