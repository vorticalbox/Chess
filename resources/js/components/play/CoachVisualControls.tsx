import { isCoachForkOriginAvailable } from '@/lib/coachChat';
import { openForkActions, showLineActions } from '@/lib/uiActions';
import type {
    CoachOpenForkOrigin,
    CoachOpenForkRequest,
    GameBranch,
    ShowLineAction,
    UiAction,
} from '@/types/play';
import { useEffect, useMemo, useState } from 'react';

export type CoachVisualControlsProps = {
    actions?: UiAction[];
    forkOrigin?: CoachOpenForkOrigin;
    branches?: GameBranch[];
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (request: CoachOpenForkRequest) => void;
};

function ShowLineControlBlock({
    line,
    onReplayLine,
    onLineStep,
}: {
    line: ShowLineAction;
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
}) {
    const frameCount = line.frames?.length ?? 0;
    const [stepIndex, setStepIndex] = useState(0);

    useEffect(() => {
        setStepIndex(0);
    }, [line]);

    const goStep = (next: number) => {
        if (frameCount === 0) {
            return;
        }
        const clamped = Math.max(0, Math.min(frameCount - 1, next));
        setStepIndex(clamped);
        onLineStep?.(line, clamped);
    };

    return (
        <div
            className="flex flex-wrap items-center gap-2 rounded border border-slate-700/80 bg-slate-900/50 p-2"
            data-testid="coach-show-line-controls"
        >
            <span className="text-xs text-slate-400">{line.label?.trim() || 'Preview line'}</span>
            {frameCount > 0 ? (
                <>
                    <button
                        type="button"
                        data-testid="coach-line-step-prev"
                        className="rounded border border-slate-600 px-2 py-1 text-xs text-slate-200 hover:bg-slate-800"
                        disabled={stepIndex <= 0}
                        onClick={() => goStep(stepIndex - 1)}
                    >
                        Step
                    </button>
                    <span className="text-xs text-slate-500" data-testid="coach-line-step-index">
                        {stepIndex + 1}/{frameCount}
                    </span>
                    <button
                        type="button"
                        data-testid="coach-line-step-next"
                        className="rounded border border-slate-600 px-2 py-1 text-xs text-slate-200 hover:bg-slate-800"
                        disabled={stepIndex >= frameCount - 1}
                        onClick={() => goStep(stepIndex + 1)}
                    >
                        Step
                    </button>
                </>
            ) : null}
            <button
                type="button"
                data-testid="coach-replay-line"
                className="rounded border border-sky-600 px-2 py-1 text-xs text-sky-200 hover:bg-sky-900/50"
                onClick={() => onReplayLine?.(line)}
            >
                Replay
            </button>
        </div>
    );
}

export default function CoachVisualControls({
    actions = [],
    forkOrigin,
    branches = [],
    onReplayLine,
    onLineStep,
    onOpenFork,
}: CoachVisualControlsProps) {
    const lines = useMemo(() => showLineActions(actions), [actions]);
    const forks = useMemo(() => openForkActions(actions), [actions]);
    const forkAvailable =
        forkOrigin != null && isCoachForkOriginAvailable(forkOrigin, branches);

    if (lines.length === 0 && forks.length === 0) {
        return null;
    }

    return (
        <div className="mt-2 flex flex-col gap-2" data-testid="coach-visual-controls">
            {lines.map((line, index) => (
                <ShowLineControlBlock
                    key={`line-${index}`}
                    line={line}
                    onReplayLine={onReplayLine}
                    onLineStep={onLineStep}
                />
            ))}
            {forks.map((fork, index) => (
                <button
                    key={`fork-${index}`}
                    type="button"
                    data-testid="coach-open-fork"
                    data-fork-label={fork.label}
                    data-fork-branch={forkOrigin?.branch_id}
                    data-fork-ply={forkOrigin?.ply_index}
                    disabled={!forkAvailable}
                    title={
                        forkOrigin != null && !forkAvailable
                            ? 'Original branch no longer exists'
                            : undefined
                    }
                    className="rounded border border-indigo-500/70 bg-indigo-950/40 px-3 py-1.5 text-left text-sm text-indigo-100 hover:bg-indigo-900/50 disabled:cursor-not-allowed disabled:opacity-40"
                    onClick={() => {
                        if (!forkOrigin || !forkAvailable) {
                            return;
                        }
                        onOpenFork?.({ ...fork, ...forkOrigin });
                    }}
                >
                    Try this fork: {fork.label}
                </button>
            ))}
        </div>
    );
}