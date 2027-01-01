import { humanMaterialDelta, opponentCaptured, playerCaptured } from '@/lib/playPreview';
import type { HumanColor, MaterialSnapshot } from '@/types/play';

const PIECE_GLYPH: Record<string, string> = {
    P: '♙',
    N: '♘',
    B: '♗',
    R: '♖',
    Q: '♕',
    p: '♟',
    n: '♞',
    b: '♝',
    r: '♜',
    q: '♛',
};

function formatDelta(delta: number): string {
    if (delta === 0) {
        return '±0';
    }
    return delta > 0 ? `+${delta}` : `${delta}`;
}

export type CapturedPiecesProps = {
    material: MaterialSnapshot;
    humanColor: HumanColor;
    side: 'opponent' | 'player';
    compact?: boolean;
};

export default function CapturedPieces({ material, humanColor, side, compact }: CapturedPiecesProps) {
    const pieces =
        (side === 'opponent' ? opponentCaptured(material, humanColor) : playerCaptured(material, humanColor)) ?? [];
    const delta = humanMaterialDelta(material, humanColor);
    const showDelta = side === 'player';

    return (
        <div
            data-testid={`captured-${side}`}
            className={`flex min-h-8 items-center justify-between gap-2 text-slate-300 ${compact ? 'text-xs' : 'text-sm'}`}
        >
            <div className="flex flex-wrap gap-0.5 tracking-tight" aria-label={`${side} captured pieces`}>
                {pieces.length === 0 ? (
                    <span className="text-slate-500">—</span>
                ) : (
                    pieces.map((p, i) => (
                        <span key={`${p}-${i}`} className="text-base leading-none opacity-90">
                            {PIECE_GLYPH[p] ?? p}
                        </span>
                    ))
                )}
            </div>
            {showDelta ? (
                <span data-testid="material-delta" className="tabular-nums text-slate-400">
                    {formatDelta(delta)}
                </span>
            ) : null}
        </div>
    );
}