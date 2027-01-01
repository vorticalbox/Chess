import {
    ANNOTATION_VIEW_SIZE,
    roleArrowColor,
    roleHighlightColor,
} from '@/lib/uiActions';
import { BOARD_SIZE, squareToVisual, type BoardOrientation } from '@/lib/boardCoords';
import type { CoachArrow, DrawArrowsAction, HighlightSquaresAction } from '@/types/play';
import { useMemo } from 'react';

export type BoardAnnotationOverlayProps = {
    orientation: BoardOrientation;
    highlights: HighlightSquaresAction[];
    arrows: DrawArrowsAction[];
};

const SQUARE_SIZE = ANNOTATION_VIEW_SIZE / BOARD_SIZE;

function squareCenter(square: string, orientation: BoardOrientation): { x: number; y: number } | null {
    const pt = squareToVisual(square, orientation, SQUARE_SIZE);
    if (!pt) {
        return null;
    }
    return { x: pt.x + SQUARE_SIZE / 2, y: pt.y + SQUARE_SIZE / 2 };
}

function ArrowGlyph({ arrow, orientation }: { arrow: CoachArrow; orientation: BoardOrientation }) {
    const from = squareCenter(arrow.from, orientation);
    const to = squareCenter(arrow.to, orientation);
    if (!from || !to) {
        return null;
    }
    const color = roleArrowColor(arrow.role);
    const dx = to.x - from.x;
    const dy = to.y - from.y;
    const len = Math.hypot(dx, dy) || 1;
    const ux = dx / len;
    const uy = dy / len;
    const head = SQUARE_SIZE * 0.22;
    const tipX = to.x - ux * (SQUARE_SIZE * 0.18);
    const tipY = to.y - uy * (SQUARE_SIZE * 0.18);
    const startX = from.x + ux * (SQUARE_SIZE * 0.12);
    const startY = from.y + uy * (SQUARE_SIZE * 0.12);
    const perpX = -uy;
    const perpY = ux;
    return (
        <g data-testid="coach-arrow" data-from={arrow.from} data-to={arrow.to}>
            <line
                x1={startX}
                y1={startY}
                x2={tipX}
                y2={tipY}
                stroke={color}
                strokeWidth={SQUARE_SIZE * 0.1}
                strokeLinecap="round"
            />
            <polygon
                points={[
                    `${to.x},${to.y}`,
                    `${tipX - ux * head + perpX * head * 0.55},${tipY - uy * head + perpY * head * 0.55}`,
                    `${tipX - ux * head - perpX * head * 0.55},${tipY - uy * head - perpY * head * 0.55}`,
                ].join(' ')}
                fill={color}
            />
        </g>
    );
}

export default function BoardAnnotationOverlay({
    orientation,
    highlights,
    arrows,
}: BoardAnnotationOverlayProps) {
    const highlightedSquares = useMemo(() => {
        const map = new Map<string, string>();
        for (const group of highlights) {
            const color = roleHighlightColor(group.role);
            for (const square of group.squares ?? []) {
                map.set(square, color);
            }
        }
        return map;
    }, [highlights]);

    if (highlightedSquares.size === 0 && arrows.length === 0) {
        return null;
    }

    return (
        <g data-testid="board-annotation-overlay" pointerEvents="none">
            {Array.from(highlightedSquares.entries()).map(([square, fill]) => {
                const pt = squareToVisual(square, orientation, SQUARE_SIZE);
                if (!pt) {
                    return null;
                }
                return (
                    <rect
                        key={`hl-${square}`}
                        data-testid="coach-highlight"
                        data-square={square}
                        x={pt.x}
                        y={pt.y}
                        width={SQUARE_SIZE}
                        height={SQUARE_SIZE}
                        fill={fill}
                        pointerEvents="none"
                    />
                );
            })}
            {arrows.flatMap((group) =>
                (group.arrows ?? []).map((arrow) => (
                    <ArrowGlyph key={`${arrow.from}-${arrow.to}-${arrow.role ?? ''}`} arrow={arrow} orientation={orientation} />
                )),
            )}
        </g>
    );
}

/** SVG overlay scaled to any board pixel size while keeping 0 0 800 800 projection. */
export function BoardAnnotationLayer(props: BoardAnnotationOverlayProps & { boardSize: number }) {
    const { boardSize, ...overlayProps } = props;
    return (
        <svg
            data-testid="board-annotation-layer"
            width={boardSize}
            height={boardSize}
            viewBox={`0 0 ${ANNOTATION_VIEW_SIZE} ${ANNOTATION_VIEW_SIZE}`}
            className="pointer-events-none absolute inset-0"
            aria-hidden
        >
            <BoardAnnotationOverlay {...overlayProps} />
        </svg>
    );
}