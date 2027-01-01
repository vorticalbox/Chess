import PlanCoachStepCard from '@/components/play/PlanCoachStepCard';
import type {
    CoachRailPlanCoachEntry,
    CoachOpenForkRequest,
    GameBranch,
    PlanCheckResponse,
    PlanCoachLevel,
    ShowLineAction,
} from '@/types/play';

export type PlanVerdictCardProps = {
    result: PlanCheckResponse;
    coachSteps?: CoachRailPlanCoachEntry[];
    coachBusy?: boolean;
    onShowMe?: () => void;
    onCoachLevel?: (level: PlanCoachLevel) => void;
    branches?: GameBranch[];
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (request: CoachOpenForkRequest) => void;
};

export default function PlanVerdictCard({
    result,
    coachSteps = [],
    coachBusy,
    onShowMe,
    onCoachLevel,
    branches,
    onReplayLine,
    onLineStep,
    onOpenFork,
}: PlanVerdictCardProps) {
    const showMeVisible =
        result.break_ply !== null &&
        result.break_ply !== undefined &&
        (result.show_me.refutation_frames.length > 0 || result.show_me.plan_frames.length > 0);

    const coachDisabled = coachBusy || !onCoachLevel;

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
            <div className="mt-4 flex flex-wrap gap-2" data-testid="plan-coach-buttons">
                <CoachLevelButton
                    testId="plan-coach-nudge"
                    label="Nudge"
                    disabled={coachDisabled}
                    onClick={() => onCoachLevel?.('nudge')}
                />
                <CoachLevelButton
                    testId="plan-coach-pointer"
                    label="Pointer"
                    disabled={coachDisabled}
                    onClick={() => onCoachLevel?.('pointer')}
                />
                <CoachLevelButton
                    testId="plan-coach-answer"
                    label="Answer"
                    disabled={coachDisabled}
                    onClick={() => onCoachLevel?.('answer')}
                />
            </div>
            {coachSteps.map((entry) => (
                <PlanCoachStepCard
                    key={`chat-${entry.id}`}
                    entry={entry}
                    branches={branches}
                    onReplayLine={onReplayLine}
                    onLineStep={onLineStep}
                    onOpenFork={onOpenFork}
                />
            ))}
            {showMeVisible && onShowMe ? (
                <button
                    type="button"
                    data-testid="plan-show-me"
                    className="mt-4 rounded-md border border-sky-600 bg-sky-900/40 px-3 py-1.5 text-sm text-sky-100 hover:bg-sky-900/60"
                    onClick={() => onShowMe?.()}
                >
                    Show me
                </button>
            ) : null}
        </article>
    );
}

function CoachLevelButton({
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
            className="rounded-md border border-amber-600/60 bg-amber-500/10 px-3 py-1.5 text-sm text-amber-100 hover:bg-amber-500/20 disabled:cursor-not-allowed disabled:opacity-40"
            disabled={disabled}
            onClick={onClick}
        >
            {label}
        </button>
    );
}