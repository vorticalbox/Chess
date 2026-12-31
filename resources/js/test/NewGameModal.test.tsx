import NewGameModal from '@/components/play/NewGameModal';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const levels = [
    { key: 'beginner', target_elo: 800 },
    { key: 'club', target_elo: 1400 },
];

describe('NewGameModal', () => {
    it('confirms white or black with level', () => {
        const onConfirm = vi.fn();
        render(
            <NewGameModal
                open
                levels={levels}
                defaultLevel="beginner"
                onClose={vi.fn()}
                onConfirm={onConfirm}
            />,
        );

        fireEvent.click(screen.getByTestId('new-color-black'));
        fireEvent.change(screen.getByTestId('new-game-level'), { target: { value: 'club' } });
        fireEvent.click(screen.getByTestId('new-game-confirm'));

        expect(onConfirm).toHaveBeenCalledWith('black', 'club');
    });
});