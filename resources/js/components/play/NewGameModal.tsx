import { levelLabel } from '@/lib/playPreview';
import type { LevelOption } from '@/types/play';

export type NewGameModalProps = {
    open: boolean;
    levels: LevelOption[];
    defaultLevel: string;
    busy?: boolean;
    onClose: () => void;
    onConfirm: (color: 'white' | 'black', level: string) => void;
};

export default function NewGameModal({
    open,
    levels,
    defaultLevel,
    busy,
    onClose,
    onConfirm,
}: NewGameModalProps) {
    if (!open) {
        return null;
    }

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/70"
            role="dialog"
            aria-modal="true"
            aria-label="New game"
            data-testid="new-game-modal"
        >
            <form
                className="w-full max-w-sm rounded-lg border border-slate-800 bg-slate-900 p-4 shadow-xl"
                onSubmit={(e) => {
                    e.preventDefault();
                    const data = new FormData(e.currentTarget);
                    const color = (data.get('color') as 'white' | 'black') ?? 'white';
                    const level = (data.get('level') as string) ?? defaultLevel;
                    onConfirm(color, level);
                }}
            >
                <h2 className="mb-3 text-lg font-medium text-slate-100">New game</h2>
                <fieldset className="mb-3" disabled={busy}>
                    <legend className="mb-2 text-sm text-slate-400">Play as</legend>
                    <div className="flex gap-3">
                        <label className="flex items-center gap-2 text-sm text-slate-200">
                            <input type="radio" name="color" value="white" defaultChecked data-testid="new-color-white" />
                            White
                        </label>
                        <label className="flex items-center gap-2 text-sm text-slate-200">
                            <input type="radio" name="color" value="black" data-testid="new-color-black" />
                            Black
                        </label>
                    </div>
                </fieldset>
                <label className="mb-4 block text-sm text-slate-400">
                    Difficulty
                    <select
                        name="level"
                        data-testid="new-game-level"
                        className="mt-1 w-full rounded-md border border-slate-700 bg-slate-950 px-2 py-2 text-slate-100"
                        defaultValue={defaultLevel}
                        disabled={busy}
                    >
                        {levels.map((lvl) => (
                            <option key={lvl.key} value={lvl.key}>
                                {levelLabel(lvl.key, lvl.label)} ({lvl.target_elo})
                            </option>
                        ))}
                    </select>
                </label>
                <div className="flex justify-end gap-2">
                    <button
                        type="button"
                        className="rounded-md px-3 py-2 text-sm text-slate-400 hover:text-slate-200"
                        onClick={onClose}
                        disabled={busy}
                    >
                        Cancel
                    </button>
                    <button
                        type="submit"
                        data-testid="new-game-confirm"
                        className="rounded-md bg-sky-600 px-3 py-2 text-sm text-white hover:bg-sky-500 disabled:opacity-50"
                        disabled={busy}
                    >
                        Start
                    </button>
                </div>
            </form>
        </div>
    );
}