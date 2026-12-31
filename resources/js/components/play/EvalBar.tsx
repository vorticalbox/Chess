import type { BoardEval } from '@/types/play';

function evalPercent(boardEval: BoardEval): { white: number; label: string } {
    if (boardEval.mate != null) {
        const matingWhite = boardEval.mate > 0;
        return {
            white: matingWhite ? 100 : 0,
            label: `M${Math.abs(boardEval.mate)}`,
        };
    }
    const cp = boardEval.cp ?? 0;
    const clamped = Math.max(-800, Math.min(800, cp));
    const sigmoid = 1 / (1 + Math.exp(-clamped / 120));
    const whitePct = Math.round(sigmoid * 100);
    return { white: whitePct, label: `${cp >= 0 ? '+' : ''}${(cp / 100).toFixed(1)}` };
}

export type EvalBarProps = {
    boardEval: BoardEval;
    visible: boolean;
};

export default function EvalBar({ boardEval, visible }: EvalBarProps) {
    if (!visible) {
        return null;
    }
    const { white, label } = evalPercent(boardEval);
    return (
        <div
            data-testid="eval-bar"
            className="flex w-10 shrink-0 flex-col overflow-hidden rounded-md border border-slate-800 bg-slate-950"
            aria-label="Evaluation bar"
        >
            <div className="flex min-h-[min(70vh,620px)] flex-col">
                <div className="bg-slate-200 transition-all" style={{ flexGrow: white, minHeight: 8 }} />
                <div className="bg-slate-900 transition-all" style={{ flexGrow: 100 - white, minHeight: 8 }} />
            </div>
            <div className="border-t border-slate-800 px-1 py-1 text-center text-[10px] tabular-nums text-slate-400">
                {label}
            </div>
        </div>
    );
}