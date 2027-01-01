import ChessBoard from '@/components/play/ChessBoard';
import { useCoachVisualActions } from '@/hooks/useCoachVisualActions';
import type { DrawArrowsAction, HighlightSquaresAction } from '@/types/play';
import { act, cleanup, fireEvent, render, renderHook, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const START_FEN =
    'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';

const highlights: HighlightSquaresAction[] = [
    { type: 'highlight_squares', squares: ['h3', 'g4'], role: 'threat' },
];

const arrows: DrawArrowsAction[] = [
    { type: 'draw_arrows', arrows: [{ from: 'h3', to: 'g4', role: 'threat' }] },
];

describe('board coach annotations', () => {
    afterEach(() => cleanup());

    it('renders highlight squares and arrows on the overlay', () => {
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="white"
                size={400}
                annotationHighlights={highlights}
                annotationArrows={arrows}
                onMove={vi.fn()}
            />,
        );

        expect(screen.getByTestId('board-annotation-layer')).toBeTruthy();
        expect(document.querySelectorAll('[data-testid="coach-highlight"]')).toHaveLength(2);
        expect(document.querySelector('[data-testid="coach-highlight"][data-square="h3"]')).toBeTruthy();
        expect(document.querySelector('[data-testid="coach-arrow"][data-from="h3"][data-to="g4"]')).toBeTruthy();
    });

    it('flip orientation moves highlight positions', () => {
        const { rerender } = render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="white"
                orientation="white"
                size={400}
                annotationHighlights={[{ type: 'highlight_squares', squares: ['a1'] }]}
                annotationArrows={[]}
                onMove={vi.fn()}
            />,
        );
        const whiteY = Number(
            document
                .querySelector('[data-testid="coach-highlight"][data-square="a1"]')
                ?.getAttribute('y'),
        );

        rerender(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="white"
                orientation="black"
                size={400}
                annotationHighlights={[{ type: 'highlight_squares', squares: ['a1'] }]}
                annotationArrows={[]}
                onMove={vi.fn()}
            />,
        );
        const blackY = Number(
            document
                .querySelector('[data-testid="coach-highlight"][data-square="a1"]')
                ?.getAttribute('y'),
        );
        expect(whiteY).not.toEqual(blackY);
    });

    it('clear marks button clears hook state', () => {
        const Probe = () => {
            const { boardMarks, applyImmediateFromActions, clearMarks } = useCoachVisualActions();
            return (
                <div>
                    <button type="button" data-testid="apply" onClick={() => applyImmediateFromActions(highlights)}>
                        apply
                    </button>
                    <button type="button" data-testid="clear-marks" onClick={() => clearMarks()}>
                        Clear marks
                    </button>
                    <span data-testid="count">
                        {boardMarks.highlights.length + boardMarks.arrows.length}
                    </span>
                </div>
            );
        };

        render(<Probe />);
        fireEvent.click(screen.getByTestId('apply'));
        expect(screen.getByTestId('count').textContent).toBe('1');
        fireEvent.click(screen.getByTestId('clear-marks'));
        expect(screen.getByTestId('count').textContent).toBe('0');
    });

    it('applyImmediateFromActions sets highlights', () => {
        const { result } = renderHook(() => useCoachVisualActions());
        act(() => {
            result.current.applyImmediateFromActions([...highlights, ...arrows]);
        });
        expect(result.current.boardMarks.highlights).toHaveLength(1);
        expect(result.current.boardMarks.arrows).toHaveLength(1);
        act(() => {
            result.current.clearMarks();
        });
        expect(result.current.boardMarks.highlights).toHaveLength(0);
    });
});