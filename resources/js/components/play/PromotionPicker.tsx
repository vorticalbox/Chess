import type { LegalMoveOption } from '@/types/play';

const PIECE_LABEL: Record<string, string> = {
    q: 'Queen',
    r: 'Rook',
    b: 'Bishop',
    n: 'Knight',
};

const PIECE_ORDER = ['q', 'r', 'b', 'n'] as const;

export type PromotionPickerProps = {
    open: boolean;
    from: string;
    to: string;
    options: LegalMoveOption[];
    onSelect: (uci: string) => void;
    onCancel?: () => void;
};

export default function PromotionPicker({
    open,
    from,
    to,
    options,
    onSelect,
    onCancel,
}: PromotionPickerProps) {
    if (!open || options.length === 0) {
        return null;
    }

    const ordered = [...options].sort((a, b) => {
        const ai = PIECE_ORDER.indexOf((a.promotion ?? 'q') as (typeof PIECE_ORDER)[number]);
        const bi = PIECE_ORDER.indexOf((b.promotion ?? 'q') as (typeof PIECE_ORDER)[number]);
        return ai - bi;
    });

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/70"
            role="dialog"
            aria-modal="true"
            aria-label="Choose promotion piece"
            data-testid="promotion-picker"
        >
            <div className="w-full max-w-xs rounded-lg border border-slate-800 bg-slate-900 p-4 shadow-xl">
                <p className="mb-3 text-sm text-slate-100">
                    Promote pawn {from} → {to}
                </p>
                <div className="grid grid-cols-2 gap-2">
                    {ordered.map((opt) => {
                        const promo = opt.promotion ?? opt.uci.slice(-1);
                        const label = PIECE_LABEL[promo] ?? promo.toUpperCase();
                        return (
                            <button
                                key={opt.uci}
                                type="button"
                                className="rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-slate-100 hover:border-sky-500 hover:bg-slate-700"
                                onClick={() => onSelect(opt.uci)}
                            >
                                {label}
                            </button>
                        );
                    })}
                </div>
                {onCancel ? (
                    <button
                        type="button"
                        className="mt-3 w-full text-center text-xs text-slate-400 hover:text-slate-200"
                        onClick={onCancel}
                    >
                        Cancel
                    </button>
                ) : null}
            </div>
        </div>
    );
}