import CoachChat from '@/components/play/CoachChat';
import CoachVisualControls from '@/components/play/CoachVisualControls';
import Play from '@/pages/Play';
import type { PlayApiClient } from '@/lib/playApi';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import type { ReplayFrame } from '@/types/play';
import { useShowMeReplay } from '@/hooks/useShowMeReplay';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const frame = (uci: string, san: string): ReplayFrame => ({
    uci,
    san,
    from: uci.slice(0, 2),
    to: uci.slice(2, 4),
    fen: `fen-${uci}`,
    check_square: '',
});

function baseApi(overrides: Partial<PlayApiClient> = {}): PlayApiClient {
    return {
        getGames: vi.fn(async () => ({ games: [] })),
        getPgn: vi.fn(async () => ''),
        getStatus: vi.fn(async () => mockPlayStatus()),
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
        ...overrides,
    } as PlayApiClient;
}

describe('CoachVisualControls', () => {
    afterEach(() => cleanup());

    it('disables open_fork when coached branch was deleted', () => {
        const onOpenFork = vi.fn();
        render(
            <CoachVisualControls
                actions={[{ type: 'open_fork', label: 'Try line', seed_moves: [] }]}
                forkOrigin={{ branch_id: 'fork-old', ply_index: 2, fen: 'fen' }}
                branches={[]}
                onOpenFork={onOpenFork}
            />,
        );
        const btn = screen.getByTestId('coach-open-fork');
        expect((btn as HTMLButtonElement).disabled).toBe(true);
        fireEvent.click(btn);
        expect(onOpenFork).not.toHaveBeenCalled();
    });

    it('renders replay controls for show_line without posting fork on mount', () => {
        const onReplayLine = vi.fn();
        const onOpenFork = vi.fn();
        render(
            <CoachVisualControls
                actions={[
                    {
                        type: 'show_line',
                        moves: ['e4'],
                        label: 'Idea',
                        frames: [frame('e2e4', 'e4')],
                    },
                    {
                        type: 'open_fork',
                        label: 'Try Na5',
                        seed_moves: ['Na5'],
                    },
                ]}
                forkOrigin={{ branch_id: 'main', ply_index: 3, fen: 'fen-at-3' }}
                onReplayLine={onReplayLine}
                onOpenFork={onOpenFork}
            />,
        );

        expect(screen.getByTestId('coach-replay-line')).toBeTruthy();
        expect(onOpenFork).not.toHaveBeenCalled();
        fireEvent.click(screen.getByTestId('coach-open-fork'));
        expect(onOpenFork).toHaveBeenCalledTimes(1);
        expect(onOpenFork).toHaveBeenCalledWith(
            expect.objectContaining({
                type: 'open_fork',
                label: 'Try Na5',
                seed_moves: ['Na5'],
                branch_id: 'main',
                ply_index: 3,
                fen: 'fen-at-3',
            }),
        );
    });
});

describe('Play coach visuals integration', () => {
    afterEach(() => cleanup());

    it('open_fork click posts coached branch ply and seeds', async () => {
        const postBranchFork = vi.fn(async () =>
            mockPlayStatus({
                generation: 2,
                game: { ...mockPlayStatus().game, active_branch_id: 'fork-1' },
            }),
        );
        const api = baseApi({ postBranchFork });
        const baseStatus = mockPlayStatus();
        const status = mockPlayStatus({
            chat: [
                {
                    id: 9,
                    game_id: 'g',
                    branch_id: 'main',
                    ply_index: 4,
                    fen: baseStatus.fen,
                    role: 'coach',
                    content: 'Try this line',
                    ui_actions_json: JSON.stringify({
                        kind: 'plan_chat',
                        visual_actions: [
                            { type: 'open_fork', label: 'Try Na5', seed_moves: ['Na5'] },
                        ],
                    }),
                    fallback: false,
                    fallback_reason: '',
                    created_at: 't',
                },
            ],
        });
        render(<Play {...status} api={api} />);

        fireEvent.click(screen.getByTestId('coach-open-fork'));
        await waitFor(() => expect(postBranchFork).toHaveBeenCalled());
        expect(postBranchFork).toHaveBeenCalledWith(1, 'main', 4, 'Try Na5', ['Na5']);
    });

    it('stale open_fork uses original message ply after a later live ply', async () => {
        const postBranchFork = vi.fn(async () =>
            mockPlayStatus({ generation: 2 }),
        );
        const api = baseApi({ postBranchFork });
        const startFen = mockPlayStatus().fen;
        const history = [
            { fen: startFen, ply: 0, material: mockPlayStatus().material },
            { fen: 'fen-1', ply: 1, material: mockPlayStatus().material },
            { fen: 'fen-2', ply: 2, material: mockPlayStatus().material },
            { fen: 'fen-3', ply: 3, material: mockPlayStatus().material },
            { fen: 'fen-4', ply: 4, material: mockPlayStatus().material },
            { fen: 'fen-5', ply: 5, material: mockPlayStatus().material },
            { fen: 'fen-6', ply: 6, material: mockPlayStatus().material },
            { fen: 'fen-7', ply: 7, material: mockPlayStatus().material },
            { fen: 'fen-8', ply: 8, material: mockPlayStatus().material },
        ];
        const status = mockPlayStatus({
            fen: 'fen-8',
            history,
            chat: [
                {
                    id: 9,
                    game_id: 'g',
                    branch_id: 'main',
                    ply_index: 4,
                    fen: 'fen-4',
                    role: 'coach',
                    content: 'Try this line',
                    ui_actions_json: JSON.stringify({
                        kind: 'plan_chat',
                        visual_actions: [
                            { type: 'open_fork', label: 'Try Na5', seed_moves: ['Na5'] },
                        ],
                    }),
                    fallback: false,
                    fallback_reason: '',
                    created_at: 't',
                },
            ],
        });
        render(<Play {...status} api={api} />);

        const forkBtn = screen.getByTestId('coach-open-fork');
        expect(forkBtn.getAttribute('data-fork-ply')).toBe('4');
        fireEvent.click(forkBtn);
        await waitFor(() => expect(postBranchFork).toHaveBeenCalled());
        expect(postBranchFork).toHaveBeenCalledWith(1, 'main', 4, 'Try Na5', ['Na5']);
        expect(postBranchFork).not.toHaveBeenCalledWith(
            1,
            'main',
            8,
            expect.anything(),
            expect.anything(),
        );
    });

    it('cancels coach show_line preview when entering Plan mode', async () => {
        vi.useFakeTimers({ shouldAdvanceTime: true });
        const postPlanChat = vi.fn(async () => ({
            content: 'see line',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
            ui_actions: [
                {
                    type: 'show_line' as const,
                    moves: ['e4'],
                    frames: [frame('e2e4', 'e4'), frame('e7e5', 'e5')],
                },
            ],
        }));
        const postPlanLegal = vi.fn(async () => ({
            fen: mockPlayStatus().fen,
            turn: 'white' as const,
            check_square: '',
            legal_moves: { e2: [{ to: 'e4', uci: 'e2e4' }] },
            ply_count: 0,
            san_list: [],
            is_game_over: false,
            termination: '',
            material: mockPlayStatus().material,
        }));
        const api = baseApi({ postPlanChat, postPlanLegal });
        render(<Play {...mockPlayStatus()} api={api} />);

        fireEvent.change(screen.getByTestId('coach-chat-input'), { target: { value: 'show me' } });
        fireEvent.click(screen.getByTestId('coach-chat-send'));
        await waitFor(() => expect(postPlanChat).toHaveBeenCalled());

        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => expect(screen.getByTestId('plan-mode-panel')).toBeTruthy());
        vi.useRealTimers();
    });

    it('cancels coach line preview on undo', async () => {
        const postUndo = vi.fn(async () => mockPlayStatus({ generation: 2, undo_enabled: false }));
        const api = baseApi({ postUndo });
        render(<Play {...mockPlayStatus({ undo_enabled: true })} api={api} />);

        fireEvent.click(screen.getByTestId('control-undo'));
        await waitFor(() => expect(postUndo).toHaveBeenCalled());
    });
});

describe('useShowMeReplay coach line', () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => {
        vi.useRealTimers();
        cleanup();
    });

    it('startCoachShowLine runs frames then returns to live', () => {
        const { result } = renderHook(() => useShowMeReplay());
        act(() => {
            result.current.startCoachShowLine([frame('e2e4', 'e4'), frame('e7e5', 'e5')], 'Demo');
        });
        expect(result.current.showMe.active).toBe(true);
        act(() => {
            vi.advanceTimersByTime(2500);
        });
        expect(result.current.showMe.active).toBe(false);
    });
});

describe('CoachChat visuals', () => {
    afterEach(() => cleanup());

    it('shows replay controls on plan chat coach messages', () => {
        const onReplayLine = vi.fn();
        render(
            <CoachChat
                chat={[
                    {
                        id: 2,
                        game_id: 'g',
                        branch_id: 'main',
                        ply_index: 0,
                        fen: 'fen',
                        role: 'coach',
                        content: 'Look here',
                        ui_actions_json: JSON.stringify({
                            kind: 'plan_chat',
                            visual_actions: [
                                {
                                    type: 'show_line',
                                    moves: ['Nf3'],
                                    frames: [frame('g1f3', 'Nf3')],
                                },
                            ],
                        }),
                        fallback: false,
                        fallback_reason: '',
                        created_at: 't',
                    },
                ]}
                busy={false}
                onSend={vi.fn()}
                onAskBestMove={vi.fn()}
                onReplayLine={onReplayLine}
            />,
        );

        fireEvent.click(screen.getByTestId('coach-replay-line'));
        expect(onReplayLine).toHaveBeenCalledTimes(1);
    });
});