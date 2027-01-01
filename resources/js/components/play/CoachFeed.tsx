import FallbackBadge from '@/components/play/FallbackBadge';
import type { CoachCard } from '@/types/play';

export type CoachFeedProps = {
    cards: CoachCard[];
};

function cardKey(card: CoachCard): string {
    return card.id ?? `ply-${card.ply_index}`;
}

export default function CoachFeed({ cards }: CoachFeedProps) {
    const sorted = [...cards].sort((a, b) => a.ply_index - b.ply_index);

    if (sorted.length === 0) {
        return (
            <div data-testid="coach-feed-empty" className="rounded-lg border border-slate-800 bg-slate-900/60 p-4 text-sm text-slate-400">
                Move coaching and grades appear here after you play.
            </div>
        );
    }

    return (
        <div data-testid="coach-feed" className="flex flex-col gap-3">
            {sorted.map((card) => (
                <article
                    key={cardKey(card)}
                    data-testid={`coach-card-${card.ply_index}`}
                    className="rounded-lg border border-slate-800 bg-slate-900/80 p-3"
                >
                    <header className="mb-2 flex flex-wrap items-center gap-2 text-xs text-slate-400">
                        <span>Ply {card.ply_index}</span>
                        {card.grade_code ? (
                            <span className="rounded bg-slate-800 px-2 py-0.5 font-medium text-slate-200">
                                {card.grade_code}
                                {card.loss_cp != null ? ` · ${card.loss_cp} cp` : ''}
                            </span>
                        ) : null}
                        <FallbackBadge fallback={card.fallback} reason={card.fallback_reason} />
                    </header>
                    {card.played_san ? (
                        <p className="mb-1 font-mono text-sm text-slate-200">{card.played_san}</p>
                    ) : null}
                    {card.content ? <p className="text-sm leading-relaxed text-slate-300">{card.content}</p> : null}
                </article>
            ))}
        </div>
    );
}