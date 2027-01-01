import Play from '@/pages/Play';
import { useSocraticHint } from '@/hooks/useSocraticHint';
import type { PlayApiClient } from '@/lib/playApi';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

function apiStub(overrides: Partial<PlayApiClient> = {}): PlayApiClient {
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
        postHint: vi.fn(async () => ({
            level: 1,
            reveal_answer: false,
            content: 'What is under attack?',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
            max_level: 3,
        })),
        postPlanChat: vi.fn(async () => ({
            content: '',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        })),
        postBranchFork: vi.fn(),
        postBranchSwitch: vi.fn(),
        postBranchDelete: vi.fn(),
        ...overrides,
    } as PlayApiClient;
}

describe('useSocraticHint', () => {
    afterEach(() => cleanup());

    it('requests levels 1 through 3 in order', async () => {
        const postHint = vi.fn(async (_g: number, opts: { level?: 1 | 2 | 3 }) => ({
            level: opts.level ?? 1,
            reveal_answer: false,
            content: `level ${opts.level}`,
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        }));
        const api = apiStub({ postHint });
        const { result, rerender } = renderHook(
            (props: { fen: string; generation: number }) =>
                useSocraticHint({
                    fen: props.fen,
                    generation: props.generation,
                    model: 'm',
                    api,
                }),
            { initialProps: { fen: 'fen-a', generation: 1 } },
        );

        await act(async () => {
            await result.current.requestHint();
        });
        await act(async () => {
            await result.current.requestHint();
        });
        await act(async () => {
            await result.current.requestHint();
        });

        expect(postHint).toHaveBeenCalledTimes(3);
        expect(result.current.hintLevel).toBe(3);
        expect(result.current.hintDisabledBase).toBe(true);

        rerender({ fen: 'fen-b', generation: 2 });
        expect(result.current.hintLevel).toBe(0);
    });

    it('resets hint level when fen changes', async () => {
        const api = apiStub();
        const { result, rerender } = renderHook(
            (props: { fen: string; generation: number }) =>
                useSocraticHint({ fen: props.fen, generation: props.generation, model: 'm', api }),
            { initialProps: { fen: 'f1', generation: 5 } },
        );

        await act(async () => {
            await result.current.requestHint();
        });
        expect(result.current.hintLevel).toBe(1);

        rerender({ fen: 'f2', generation: 5 });
        expect(result.current.hintLevel).toBe(0);
    });
});

describe('Play Socratic hint UI', () => {
    afterEach(() => cleanup());

    it('disables Hint control during Plan Mode', async () => {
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

        render(
            <Play
                {...mockPlayStatus({ can_plan: true })}
                api={apiStub({ postPlanLegal })}
            />,
        );

        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() =>
            expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'false'),
        );

        expect(screen.getByTestId('control-hint')).toBeDisabled();
    });

    it('shows fallback badge on hydrated hint card', () => {
        render(
            <Play
                {...mockPlayStatus({
                    chat: [
                        {
                            id: 12,
                            game_id: 'game-1',
                            branch_id: 'main',
                            ply_index: 1,
                            fen: mockPlayStatus().fen,
                            role: 'coach',
                            content: 'What is urgent?',
                            ui_actions_json: JSON.stringify({ kind: 'socratic_hint', level: 1, reveal: false }),
                            fallback: true,
                            fallback_reason: 'no LLM',
                            created_at: '2026-01-01T00:00:01Z',
                        },
                    ],
                })}
                api={apiStub()}
            />,
        );

        expect(screen.getByTestId('socratic-hint-level-1')).toBeInTheDocument();
        expect(screen.getByTestId('fallback-badge')).toHaveTextContent('no LLM');
    });

    it('calls postHint when Hint control is clicked', async () => {
        const postHint = vi.fn(async () => ({
            level: 1,
            reveal_answer: false,
            content: 'Think about safety.',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        }));
        const getStatus = vi.fn(async () =>
            mockPlayStatus({
                chat: [
                    {
                        id: 3,
                        game_id: 'game-1',
                        branch_id: 'main',
                        ply_index: 0,
                        fen: mockPlayStatus().fen,
                        role: 'coach',
                        content: 'Think about safety.',
                        ui_actions_json: JSON.stringify({ kind: 'socratic_hint', level: 1, reveal: false }),
                        fallback: false,
                        fallback_reason: '',
                        created_at: '2026-01-01T00:00:02Z',
                    },
                ],
            }),
        );

        render(<Play {...mockPlayStatus()} api={apiStub({ postHint, getStatus })} />);
        fireEvent.click(screen.getByTestId('control-hint'));

        await waitFor(() => expect(postHint).toHaveBeenCalled());
        expect(postHint).toHaveBeenCalledWith(
            expect.any(Number),
            expect.objectContaining({ level: 1 }),
        );
    });
});