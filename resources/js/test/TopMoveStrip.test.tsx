import TopMoveStrip from '@/components/play/TopMoveStrip';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

describe('TopMoveStrip', () => {
    it('selects preview ply on move click', () => {
        const onSelect = vi.fn();
        const history = mockPlayStatus().history.concat([
            {
                fen: 'x',
                ply: 1,
                san: 'e4',
                material: emptyMaterial,
            },
            {
                fen: 'y',
                ply: 2,
                san: 'e5',
                material: emptyMaterial,
            },
        ]);

        render(
            <TopMoveStrip
                history={history}
                activePly={2}
                livePly={2}
                onSelectPly={onSelect}
                onBackToLive={vi.fn()}
            />,
        );

        fireEvent.click(screen.getByTestId('move-ply-1'));
        expect(onSelect).toHaveBeenCalledWith(1);
    });

    it('shows back to live when previewing', () => {
        render(
            <TopMoveStrip
                history={mockPlayStatus().history}
                activePly={0}
                livePly={1}
                onSelectPly={vi.fn()}
                onBackToLive={vi.fn()}
            />,
        );
        expect(screen.getByTestId('back-to-live')).toBeInTheDocument();
    });
});