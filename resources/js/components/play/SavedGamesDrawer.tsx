import { levelLabel } from '@/lib/playPreview';
import type { SavedGameListItem } from '@/types/play';

export type SavedGamesDrawerProps = {
    open: boolean;
    games: SavedGameListItem[];
    loading?: boolean;
    onClose: () => void;
    onLoad: (gameId: string) => void;
};

export default function SavedGamesDrawer({ open, games, loading, onClose, onLoad }: SavedGamesDrawerProps) {
    if (!open) {
        return null;
    }

    return (
        <div className="fixed inset-0 z-50 flex justify-end bg-slate-950/50" data-testid="saved-games-drawer">
            <aside className="flex h-full w-full max-w-md flex-col border-l border-slate-800 bg-slate-900 shadow-2xl">
                <header className="flex items-center justify-between border-b border-slate-800 px-4 py-3">
                    <h2 className="text-lg font-medium text-slate-100">Saved games</h2>
                    <button type="button" className="text-slate-400 hover:text-slate-200" onClick={onClose}>
                        Close
                    </button>
                </header>
                <div className="flex-1 overflow-y-auto p-4">
                    {loading ? <p className="text-sm text-slate-400">Loading…</p> : null}
                    {!loading && games.length === 0 ? (
                        <p className="text-sm text-slate-400">No saved games yet.</p>
                    ) : null}
                    <ul className="flex flex-col gap-2">
                        {games.map((g) => (
                            <li key={g.id}>
                                <button
                                    type="button"
                                    data-testid={`load-game-${g.id}`}
                                    className="w-full rounded-lg border border-slate-800 bg-slate-950/60 p-3 text-left hover:border-slate-600"
                                    onClick={() => onLoad(g.id)}
                                >
                                    <div className="text-sm font-medium text-slate-100">
                                        {g.human_color} vs engine · {levelLabel(g.level_key)}
                                    </div>
                                    <div className="mt-1 text-xs text-slate-400">
                                        {g.status}
                                        {g.result ? ` · ${g.result}` : ''}
                                        {typeof g.move_count === 'number' ? ` · ${g.move_count} plies` : ''}
                                    </div>
                                </button>
                            </li>
                        ))}
                    </ul>
                </div>
            </aside>
        </div>
    );
}