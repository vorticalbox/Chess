import SavedGamesDrawer from '@/components/play/SavedGamesDrawer';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

describe('SavedGamesDrawer', () => {
    it('invokes load callback with game id', () => {
        const onLoad = vi.fn();
        render(
            <SavedGamesDrawer
                open
                games={[
                    {
                        id: 'g-42',
                        created_at: '',
                        updated_at: '',
                        human_color: 'white',
                        level_key: 'beginner',
                        status: 'active',
                        move_count: 4,
                    },
                ]}
                onClose={vi.fn()}
                onLoad={onLoad}
            />,
        );

        fireEvent.click(screen.getByTestId('load-game-g-42'));
        expect(onLoad).toHaveBeenCalledWith('g-42');
    });

    it('omits ply count when the server did not send move_count', () => {
        render(
            <SavedGamesDrawer
                open
                games={[
                    {
                        id: 'g-no-plies',
                        created_at: '',
                        updated_at: '',
                        human_color: 'black',
                        level_key: 'intermediate',
                        status: 'completed',
                        result: 'white_wins',
                    },
                ]}
                onClose={vi.fn()}
                onLoad={vi.fn()}
            />,
        );

        expect(screen.getByTestId('load-game-g-no-plies').textContent).not.toContain('undefined');
        expect(screen.getByTestId('load-game-g-no-plies').textContent).not.toContain('plies');
    });
});