import PlanCoachStepCard from '@/components/play/PlanCoachStepCard';
import SocraticHintCard from '@/components/play/SocraticHintCard';
import { hintEntriesFromChat, planCoachEntriesFromChat } from '@/lib/coachChat';
import type { ChatMessage, CoachOpenForkRequest, GameBranch, ShowLineAction } from '@/types/play';

export type CoachRailProps = {
    chat: ChatMessage[];
    /** When set, plan coach rows for other plans still render here; current plan coach may render under verdict. */
    excludePlanId?: string | null;
    branches?: GameBranch[];
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (request: CoachOpenForkRequest) => void;
    socraticActions?: {
        hintDisabled: boolean;
        revealDisabled: boolean;
        onRequestHint: () => void;
        onRevealAnswer: () => void;
    };
};

export default function CoachRail({
    chat,
    excludePlanId,
    branches,
    onReplayLine,
    onLineStep,
    onOpenFork,
    socraticActions,
}: CoachRailProps) {
    const planRows = planCoachEntriesFromChat(chat).filter(
        (row) => excludePlanId == null || row.plan_id !== excludePlanId,
    );
    const hintRows = hintEntriesFromChat(chat);
    const latestHintId = hintRows.length > 0 ? hintRows[hintRows.length - 1]?.id : null;

    if (planRows.length === 0 && hintRows.length === 0) {
        return null;
    }

    return (
        <div data-testid="coach-rail-chat" className="flex flex-col">
            {planRows.map((entry) => (
                <div key={`chat-${entry.id}`} className="mb-2">
                    <PlanCoachStepCard
                        entry={entry}
                        branches={branches}
                        onReplayLine={onReplayLine}
                        onLineStep={onLineStep}
                        onOpenFork={onOpenFork}
                    />
                </div>
            ))}
            {hintRows.map((entry) => (
                <SocraticHintCard
                    key={`chat-${entry.id}`}
                    entry={entry}
                    showActions={socraticActions != null && entry.id === latestHintId && !entry.reveal}
                    hintDisabled={socraticActions?.hintDisabled}
                    revealDisabled={socraticActions?.revealDisabled}
                    onRequestHint={socraticActions?.onRequestHint}
                    onRevealAnswer={socraticActions?.onRevealAnswer}
                    branches={branches}
                    onReplayLine={onReplayLine}
                    onLineStep={onLineStep}
                    onOpenFork={onOpenFork}
                />
            ))}
        </div>
    );
}