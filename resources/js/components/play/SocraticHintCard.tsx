import CoachVisualControls from '@/components/play/CoachVisualControls';
import FallbackBadge from '@/components/play/FallbackBadge';
import type { CoachRailHintEntry, CoachOpenForkRequest, GameBranch, ShowLineAction } from '@/types/play';

export type SocraticHintCardProps = {
    entry: CoachRailHintEntry;
    showActions?: boolean;
    hintDisabled?: boolean;
    revealDisabled?: boolean;
    onRequestHint?: () => void;
    onRevealAnswer?: () => void;
    branches?: GameBranch[];
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (request: CoachOpenForkRequest) => void;
};

export default function SocraticHintCard({
    entry,
    showActions,
    hintDisabled,
    revealDisabled,
    onRequestHint,
    onRevealAnswer,
    branches,
    onReplayLine,
    onLineStep,
    onOpenFork,
}: SocraticHintCardProps) {
    const title = entry.reveal ? 'Answer' : `Hint level ${entry.level}`;

    return (
        <article
            data-testid={entry.reveal ? 'socratic-hint-answer' : `socratic-hint-level-${entry.level}`}
            data-chat-id={typeof entry.id === 'number' ? entry.id : undefined}
            className="mb-3 rounded-lg border border-slate-700 bg-slate-900/90 p-4 text-slate-100"
        >
            <header className="mb-2 flex flex-wrap items-center gap-2">
                <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-400">{title}</h2>
                <FallbackBadge fallback={entry.fallback} reason={entry.fallback_reason} />
            </header>
            <p className="text-sm leading-relaxed text-slate-200">{entry.content}</p>
            <CoachVisualControls
                actions={entry.visual_actions}
                forkOrigin={{
                    branch_id: entry.branch_id,
                    ply_index: entry.ply_index,
                    fen: entry.fen,
                }}
                branches={branches}
                onReplayLine={onReplayLine}
                onLineStep={onLineStep}
                onOpenFork={onOpenFork}
            />
            {showActions ? (
                <div className="mt-3 flex flex-wrap gap-2">
                    <button
                        type="button"
                        data-testid="socratic-hint-more"
                        className="rounded-md border border-slate-600 bg-slate-800 px-3 py-1.5 text-sm text-slate-100 hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-40"
                        disabled={hintDisabled}
                        onClick={() => onRequestHint?.()}
                    >
                        Hint
                    </button>
                    <button
                        type="button"
                        data-testid="socratic-show-answer"
                        className="rounded-md border border-sky-600 bg-sky-900/40 px-3 py-1.5 text-sm text-sky-100 hover:bg-sky-900/60 disabled:cursor-not-allowed disabled:opacity-40"
                        disabled={revealDisabled}
                        onClick={() => onRevealAnswer?.()}
                    >
                        Show me the answer
                    </button>
                </div>
            ) : null}
        </article>
    );
}