import PlayControls from '@/components/play/PlayControls';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

describe('PlayControls', () => {
    afterEach(() => cleanup());
    it('disables resign and draw when game is completed', () => {
        render(
            <PlayControls
                undoEnabled={false}
                canOfferDraw
                gameActive={false}
                onUndo={vi.fn()}
                onFlip={vi.fn()}
                onResign={vi.fn()}
                onDraw={vi.fn()}
                onNewGame={vi.fn()}
                onCopyPgn={vi.fn()}
                onDownloadPgn={vi.fn()}
            />,
        );

        expect(screen.getByTestId('control-resign')).toBeDisabled();
        expect(screen.getByTestId('control-draw')).toBeDisabled();
    });

    it('enables draw when game is active and can_offer_draw is true', () => {
        render(
            <PlayControls
                undoEnabled
                canOfferDraw
                gameActive
                onUndo={vi.fn()}
                onFlip={vi.fn()}
                onResign={vi.fn()}
                onDraw={vi.fn()}
                onNewGame={vi.fn()}
                onCopyPgn={vi.fn()}
                onDownloadPgn={vi.fn()}
            />,
        );
        expect(screen.getByTestId('control-draw')).toBeEnabled();
    });

    it('disables draw when can_offer_draw is false', () => {
        render(
            <PlayControls
                undoEnabled
                canOfferDraw={false}
                gameActive
                onUndo={vi.fn()}
                onFlip={vi.fn()}
                onResign={vi.fn()}
                onDraw={vi.fn()}
                onNewGame={vi.fn()}
                onCopyPgn={vi.fn()}
                onDownloadPgn={vi.fn()}
            />,
        );
        expect(screen.getByTestId('control-draw')).toBeDisabled();
    });

    it('calls resign handler when active', () => {
        const onResign = vi.fn();
        render(
            <PlayControls
                undoEnabled
                canOfferDraw
                gameActive
                onUndo={vi.fn()}
                onFlip={vi.fn()}
                onResign={onResign}
                onDraw={vi.fn()}
                onNewGame={vi.fn()}
                onCopyPgn={vi.fn()}
                onDownloadPgn={vi.fn()}
            />,
        );
        fireEvent.click(screen.getByTestId('control-resign'));
        expect(onResign).toHaveBeenCalled();
    });
});