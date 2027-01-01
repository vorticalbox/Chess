import { useShowMeReplay } from '@/hooks/useShowMeReplay';
import Play from '@/pages/Play';
import type { PlayApiClient } from '@/lib/playApi';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import type { PlanCheckResponse, PlanLegalResponse, ReplayFrame } from '@/types/play';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const frame = (uci: string, san: string): ReplayFrame => ({
    uci,
    san,
    from: uci.slice(0, 2),
    to: uci.slice(2, 4),
    fen: `fen-after-${uci}`,
    check_square: '',
});

function verdictApi(): PlayApiClient {
    const legal: PlanLegalResponse = {
        fen: mockPlayStatus().fen,
        turn: 'white',
        check_square: '',
        legal_moves: { e2: [{ to: 'e4', uci: 'e2e4' }] },
        ply_count: 1,
        san_list: ['e4'],
        is_game_over: false,
        termination: '',
        material: emptyMaterial,
    };
    const check: PlanCheckResponse = {
        plan_id: 'p1',
        anchor_ply: 0,
        start_fen: mockPlayStatus().fen,
        human_color: 'white',
        note: '',
        holds: false,
        break_ply: 0,
        break_kind: 'player_blunder',
        opponent_had_better: false,
        summary: 'breaks',
        plies: [],
        move_verdicts: ['bad'],
        show_me: {
            plan_frames: [frame('e2e4', 'e4')],
            refutation_frames: [frame('d1h5', 'Qh5+')],
        },
    };
    return {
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
        postPlanLegal: vi.fn(async (_g, moves) => ({
            ...legal,
            ply_count: moves.length,
            san_list: moves.length ? ['e4'] : [],
        })),
        postPlanCheck: vi.fn(async () => check),
        postPlanCoach: vi.fn(),
        postHint: vi.fn(),
        postPlanChat: vi.fn(),
        postBranchFork: vi.fn(),
        postBranchSwitch: vi.fn(),
        postBranchDelete: vi.fn(),
    } as PlayApiClient;
}

async function waitForPlanReady() {
    await waitFor(() =>
        expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'false'),
    );
}

async function completePlanForVerdict(api: PlayApiClient = verdictApi()) {
    fireEvent.click(screen.getByTestId('control-plan'));
    await waitFor(() => screen.getByTestId('planning-banner'));
    await waitForPlanReady();
    fireEvent.click(document.querySelector('[data-square="e2"]')!);
    fireEvent.click(document.querySelector('[data-square="e4"]')!);
    await waitForPlanReady();
    await waitFor(() => expect(api.postPlanLegal).toHaveBeenCalledTimes(2));
    await waitFor(() => expect(screen.getByTestId('plan-done')).toBeEnabled());
    fireEvent.click(screen.getByTestId('plan-done'));
    await waitFor(() => screen.getByTestId('plan-verdict-card'));
}

describe('useShowMeReplay', () => {
    beforeEach(() => {
        vi.useFakeTimers();
    });
    afterEach(() => {
        vi.useRealTimers();
        cleanup();
    });

    it('steps through plan frames then clears', async () => {
        const { result } = renderHook(() => useShowMeReplay());
        act(() => {
            result.current.startShowMe([frame('e2e4', 'e4')], []);
        });
        expect(result.current.showMe.active).toBe(true);
        expect(result.current.showMe.previewState?.fen).toContain('e2e4');
        await act(async () => {
            vi.advanceTimersByTime(600);
        });
        await act(async () => {
            vi.advanceTimersByTime(1200);
        });
        expect(result.current.showMe.active).toBe(false);
        expect(result.current.showMe.previewState).toBeNull();
    });

    it('cancelShowMe stops replay', () => {
        const { result } = renderHook(() => useShowMeReplay());
        act(() => {
            result.current.startShowMe([frame('e2e4', 'e4'), frame('e7e5', 'e5')], []);
        });
        act(() => {
            result.current.cancelShowMe();
        });
        expect(result.current.showMe.active).toBe(false);
        expect(result.current.showMe.previewState).toBeNull();
    });
});

describe('Show me cancel on interaction', () => {
    afterEach(() => cleanup());

    function InteractionHarness() {
        const { showMe, startShowMe, cancelShowMe } = useShowMeReplay();
        return (
            <div>
                <section
                    aria-label="Board zone"
                    onPointerDown={() => {
                        if (showMe.active) {
                            cancelShowMe();
                        }
                    }}
                >
                    <button
                        type="button"
                        data-testid="start-show-me"
                        onClick={() => startShowMe([frame('e2e4', 'e4')], [])}
                    >
                        Start
                    </button>
                </section>
                <div
                    data-testid="controls"
                    onPointerDown={() => {
                        if (showMe.active) {
                            cancelShowMe();
                        }
                    }}
                >
                    <span data-testid="show-me-active">{String(showMe.active)}</span>
                </div>
            </div>
        );
    }

    it('cancels on board zone pointer', () => {
        render(<InteractionHarness />);
        fireEvent.click(screen.getByTestId('start-show-me'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('true');
        fireEvent.pointerDown(screen.getByLabelText('Board zone'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('false');
    });

    it('cancels on control pointer', () => {
        render(<InteractionHarness />);
        fireEvent.click(screen.getByTestId('start-show-me'));
        fireEvent.pointerDown(screen.getByTestId('controls'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('false');
    });
});

describe('Show me in Play', () => {
    afterEach(() => cleanup());

    it('Escape cancels Show me replay', async () => {
        const api = verdictApi();
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        await completePlanForVerdict(api);
        fireEvent.click(screen.getByTestId('plan-show-me'));
        await waitFor(() => expect(screen.getByText(/Plan — e4/)).toBeInTheDocument());
        fireEvent.keyDown(window, { key: 'Escape' });
        await waitFor(() => expect(screen.queryByText(/Plan — e4/)).not.toBeInTheDocument());
    });

    it('cancels Show me on coach rail, header, top strip, and any key', async () => {
        const api = verdictApi();
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        await completePlanForVerdict(api);
        fireEvent.click(screen.getByTestId('plan-show-me'));
        await waitFor(() => expect(screen.getByText(/Plan — e4/)).toBeInTheDocument());

        fireEvent.click(screen.getByTestId('coach-rail'));
        await waitFor(() => expect(screen.queryByText(/Plan — e4/)).not.toBeInTheDocument());

        fireEvent.click(screen.getByTestId('plan-show-me'));
        await waitFor(() => expect(screen.getByText(/Plan — e4/)).toBeInTheDocument());
        fireEvent.click(screen.getByTestId('level-selector'));
        await waitFor(() => expect(screen.queryByText(/Plan — e4/)).not.toBeInTheDocument());

        fireEvent.click(screen.getByTestId('plan-show-me'));
        await waitFor(() => expect(screen.getByText(/Plan — e4/)).toBeInTheDocument());
        fireEvent.click(screen.getByTestId('top-move-strip-wrap'));
        await waitFor(() => expect(screen.queryByText(/Plan — e4/)).not.toBeInTheDocument());

        fireEvent.click(screen.getByTestId('plan-show-me'));
        await waitFor(() => expect(screen.getByText(/Plan — e4/)).toBeInTheDocument());
        fireEvent.keyDown(window, { key: 'a' });
        await waitFor(() => expect(screen.queryByText(/Plan — e4/)).not.toBeInTheDocument());
    });
});