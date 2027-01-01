import Play from '@/pages/Play';
import type { PlayApiClient } from '@/lib/playApi';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const api: PlayApiClient = {
    getGames: vi.fn(async () => ({ games: [] })),
    getPgn: vi.fn(async () => ''),
    getStatus: vi.fn(),
    getProfile: vi.fn(),
    postMove: vi.fn(),
    postMoveCoach: vi.fn(),
    postNewGame: vi.fn(),
    postModel: vi.fn(),
    postLevel: vi.fn(),
    postUndo: vi.fn(),
    postResign: vi.fn(),
    postDraw: vi.fn(),
    postLoadGame: vi.fn(),
    postPlanLegal: vi.fn(),
    postPlanCheck: vi.fn(),
    postPlanCoach: vi.fn(),
    postHint: vi.fn(),
    postPlanChat: vi.fn(),
    postBranchFork: vi.fn(),
    postBranchSwitch: vi.fn(),
    postBranchDelete: vi.fn(),
};

describe('Coach rail resume from chat', () => {
    afterEach(() => cleanup());

    it('hydrates plan_coach and socratic_hint from initial.chat with distinct keys', () => {
        const chat = [
            {
                id: 1,
                game_id: 'game-1',
                branch_id: 'main',
                ply_index: 2,
                fen: 'f',
                role: 'coach',
                content: 'Move coach only',
                ui_actions_json: '',
                fallback: false,
                fallback_reason: '',
                created_at: '2026-01-01T00:00:00Z',
            },
            {
                id: 2,
                game_id: 'game-1',
                branch_id: 'main',
                ply_index: 2,
                fen: 'f',
                role: 'coach',
                content: 'Nudge text',
                ui_actions_json: JSON.stringify({ kind: 'plan_coach', level: 'nudge', plan_id: 'p1' }),
                fallback: false,
                fallback_reason: '',
                created_at: '2026-01-01T00:00:01Z',
            },
            {
                id: 3,
                game_id: 'game-1',
                branch_id: 'main',
                ply_index: 2,
                fen: 'f',
                role: 'coach',
                content: 'Pointer text',
                ui_actions_json: JSON.stringify({ kind: 'plan_coach', level: 'pointer', plan_id: 'p1' }),
                fallback: false,
                fallback_reason: '',
                created_at: '2026-01-01T00:00:02Z',
            },
            {
                id: 4,
                game_id: 'game-1',
                branch_id: 'main',
                ply_index: 3,
                fen: 'f',
                role: 'coach',
                content: 'Hint question',
                ui_actions_json: JSON.stringify({ kind: 'socratic_hint', level: 2, reveal: false }),
                fallback: false,
                fallback_reason: '',
                created_at: '2026-01-01T00:00:03Z',
            },
        ];

        const { container } = render(
            <Play
                {...mockPlayStatus({ chat, coaching_cards: [{ ply_index: 2, content: 'Merged ply card' }] })}
                api={api}
            />,
        );

        expect(screen.getByTestId('plan-coach-step-nudge')).toHaveTextContent('Nudge text');
        expect(screen.getByTestId('plan-coach-step-pointer')).toHaveTextContent('Pointer text');
        expect(screen.getByTestId('socratic-hint-level-2')).toHaveTextContent('Hint question');

        const keys = [...container.querySelectorAll('[data-chat-id]')].map((el) => el.getAttribute('data-chat-id'));
        expect(keys).toEqual(expect.arrayContaining(['2', '3', '4']));
        expect(new Set(keys).size).toBe(keys.length);

        expect(screen.getByTestId('coach-feed')).toHaveTextContent('Merged ply card');
        expect(screen.getByTestId('coach-feed')).not.toHaveTextContent('Nudge text');
    });
});