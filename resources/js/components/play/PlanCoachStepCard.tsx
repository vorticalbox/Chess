import CoachVisualControls from '@/components/play/CoachVisualControls';
import FallbackBadge from '@/components/play/FallbackBadge';
import { coachLevelLabel } from '@/lib/coachChat';
import type { CoachRailPlanCoachEntry, OpenForkAction, ShowLineAction } from '@/types/play';

export type PlanCoachStepCardProps = {
    entry: CoachRailPlanCoachEntry;
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (action: OpenForkAction) => void;
};

export default function PlanCoachStepCard({
    entry,
    onReplayLine,
    onLineStep,
    onOpenFork,
}: PlanCoachStepCardProps) {
    return (
        <article
            data-testid={`plan-coach-step-${entry.level}`}
            data-chat-id={typeof entry.id === 'number' ? entry.id : undefined}
            className="mt-2 rounded-md border border-slate-800 bg-slate-950/60 p-3"
        >
            <header className="mb-1 flex flex-wrap items-center gap-2 text-xs font-medium uppercase tracking-wide text-amber-400/90">
                <span>{coachLevelLabel(entry.level)}</span>
                <FallbackBadge fallback={entry.fallback} reason={entry.fallback_reason} />
            </header>
            <p className="text-sm leading-relaxed text-slate-300">{entry.content}</p>
            <CoachVisualControls
                actions={entry.visual_actions}
                onReplayLine={onReplayLine}
                onLineStep={onLineStep}
                onOpenFork={onOpenFork}
            />
        </article>
    );
}