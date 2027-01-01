import CoachVisualControls from '@/components/play/CoachVisualControls';
import FallbackBadge from '@/components/play/FallbackBadge';
import { planChatEntriesFromChat } from '@/lib/coachChat';
import type { CoachOpenForkRequest, GameBranch, ShowLineAction } from '@/types/play';
import type { ChatMessage } from '@/types/play';
import { type FormEvent, useCallback, useEffect, useRef, useState } from 'react';

export type CoachChatProps = {
    chat: ChatMessage[];
    busy: boolean;
    disabled?: boolean;
    onSend: (message: string) => void | Promise<void>;
    onAskBestMove: () => void | Promise<void>;
    branches?: GameBranch[];
    onReplayLine?: (action: ShowLineAction) => void;
    onLineStep?: (action: ShowLineAction, frameIndex: number) => void;
    onOpenFork?: (request: CoachOpenForkRequest) => void;
    /** When true, render only the scrollable message log (composer rendered separately). */
    logOnly?: boolean;
    /** When true, render only the sticky composer (log rendered in the scroll region above). */
    composerOnly?: boolean;
};

function CoachChatLog({
    chat,
    branches,
    onReplayLine,
    onLineStep,
    onOpenFork,
}: Pick<CoachChatProps, 'chat' | 'branches' | 'onReplayLine' | 'onLineStep' | 'onOpenFork'>) {
    const entries = planChatEntriesFromChat(chat);
    const endRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (typeof endRef.current?.scrollIntoView === 'function') {
            endRef.current.scrollIntoView({ block: 'nearest' });
        }
    }, [entries.length]);

    return (
        <div data-testid="coach-chat-log" className="flex flex-col gap-2 pb-2">
            {entries.length === 0 ? (
                <p className="text-center text-xs text-slate-500">
                    Ask questions about your plans and the position here.
                </p>
            ) : null}
            {entries.map((entry) => {
                if (entry.kind === 'divider') {
                    return (
                        <div
                            key={`divider-${entry.id}`}
                            data-testid="coach-chat-divider"
                            className="py-2 text-center text-xs text-slate-500"
                        >
                            {entry.content}
                        </div>
                    );
                }
                if (entry.kind === 'user') {
                    return (
                        <div
                            key={`user-${entry.id}`}
                            data-testid="coach-chat-user"
                            data-chat-id={entry.id}
                            className="ml-6 rounded-md border border-sky-800/50 bg-sky-950/40 p-2.5 text-sm leading-relaxed text-slate-200"
                        >
                            {entry.content}
                        </div>
                    );
                }
                return (
                    <article
                        key={`coach-${entry.id}`}
                        data-testid="coach-chat-coach"
                        data-chat-id={entry.id}
                        className="mr-6 rounded-md border border-slate-800 bg-slate-950/60 p-2.5 text-sm leading-relaxed text-slate-300"
                    >
                        <header className="mb-1">
                            <FallbackBadge fallback={entry.fallback} reason={entry.fallback_reason} />
                        </header>
                        <p>{entry.content}</p>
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
                    </article>
                );
            })}
            <div ref={endRef} />
        </div>
    );
}

function CoachChatComposer({
    busy,
    disabled,
    onSend,
    onAskBestMove,
}: Pick<CoachChatProps, 'busy' | 'disabled' | 'onSend' | 'onAskBestMove'>) {
    const [draft, setDraft] = useState('');
    const inputDisabled = Boolean(disabled) || busy;

    const handleSubmit = useCallback(
        (event: FormEvent) => {
            event.preventDefault();
            const text = draft.trim();
            if (!text || inputDisabled) {
                return;
            }
            setDraft('');
            void onSend(text);
        },
        [draft, inputDisabled, onSend],
    );

    return (
        <form
            data-testid="coach-chat-composer"
            className="shrink-0 border-t border-slate-800 bg-[var(--play-canvas,#0b1120)] pt-3"
            onSubmit={handleSubmit}
        >
            <label className="sr-only" htmlFor="coach-chat-input">
                Ask the coach
            </label>
            <textarea
                id="coach-chat-input"
                data-testid="coach-chat-input"
                rows={2}
                value={draft}
                disabled={inputDisabled}
                placeholder="Ask the coach about this position..."
                className="mb-2 w-full resize-none rounded-md border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-500 focus:border-sky-600 focus:outline-none disabled:opacity-50"
                onChange={(e) => setDraft(e.target.value)}
            />
            <div className="flex flex-wrap items-center gap-2">
                <button
                    type="submit"
                    data-testid="coach-chat-send"
                    disabled={inputDisabled || !draft.trim()}
                    className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-500 disabled:cursor-not-allowed disabled:opacity-50"
                >
                    Send
                </button>
                <button
                    type="button"
                    data-testid="coach-chat-reveal"
                    disabled={inputDisabled}
                    className="rounded-md border border-slate-600 px-3 py-1.5 text-sm text-slate-300 hover:border-slate-500 hover:text-slate-100 disabled:cursor-not-allowed disabled:opacity-50"
                    onClick={() => void onAskBestMove()}
                >
                    Ask for best move
                </button>
            </div>
        </form>
    );
}

export default function CoachChat({
    chat,
    busy,
    disabled,
    onSend,
    onAskBestMove,
    branches,
    onReplayLine,
    onLineStep,
    onOpenFork,
    logOnly,
    composerOnly,
}: CoachChatProps) {
    if (logOnly) {
        return (
            <CoachChatLog
                chat={chat}
                branches={branches}
                onReplayLine={onReplayLine}
                onLineStep={onLineStep}
                onOpenFork={onOpenFork}
            />
        );
    }
    if (composerOnly) {
        return (
            <CoachChatComposer
                busy={busy}
                disabled={disabled}
                onSend={onSend}
                onAskBestMove={onAskBestMove}
            />
        );
    }

    return (
        <div data-testid="coach-chat" className="flex min-h-0 flex-col">
            <div className="min-h-0 flex-1 overflow-y-auto">
                <CoachChatLog
                    chat={chat}
                    branches={branches}
                    onReplayLine={onReplayLine}
                    onLineStep={onLineStep}
                    onOpenFork={onOpenFork}
                />
            </div>
            <CoachChatComposer
                busy={busy}
                disabled={disabled}
                onSend={onSend}
                onAskBestMove={onAskBestMove}
            />
        </div>
    );
}