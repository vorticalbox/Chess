import MoveInspectPopover from '@/components/play/MoveInspectPopover';
import SavedPlanCard, { planBranchToCheckResponse } from '@/components/play/SavedPlanCard';
import { useShowMeReplay } from '@/hooks/useShowMeReplay';
import Play from '@/pages/Play';
import type { PlayApiClient } from '@/lib/playApi';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import type { HistoryFrame, PlanBranch, PlanCheckResponse, ReplayFrame } from '@/types/play';
import {
    act,
    cleanup,
    fireEvent,
    render,
    renderHook,
    screen,
    waitFor,
} from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const BRANCH_ROOT_FEN = 'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';
const PLY11_FEN = 'rnbqkbnr/pp1ppppp/2p5/8/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2';

function frame(fen: string, uci: string, san: string): ReplayFrame {
    return {
        uci,
        san,
        from: uci.slice(0, 2),
        to: uci.slice(2, 4),
        fen,
        check_square: '',
    };
}

function mockResultJson(overrides: Partial<PlanCheckResponse> = {}): string {
    const body: PlanCheckResponse = {
        plan_id: 'ignored',
        anchor_ply: 11,
        start_fen: PLY11_FEN,
        human_color: 'white',
        note: '',
        holds: false,
        break_ply: 1,
        break_kind: 'player_blunder',
        opponent_had_better: false,
        summary: 'Plan breaks.',
        plies: [],
        move_verdicts: ['1. d4 — risky'],
        show_me: {
            plan_frames: [frame('fen-after-d4', 'd2d4', 'd4')],
            refutation_frames: [],
        },
        ...overrides,
    };
    return JSON.stringify(body);
}

function mockPlan(overrides: Partial<PlanBranch> = {}): PlanBranch {
    return {
        id: 'plan-a',
        game_id: 'game-1',
        branch_id: 'main',
        ply_index: 11,
        start_fen: PLY11_FEN,
        moves_uci_json: '["d2d4"]',
        moves_san_json: '["d4"]',
        note: 'attack the wing',
        holds: 0,
        break_ply: 1,
        result_json: mockResultJson(),
        created_at: '2026-01-01T00:00:00Z',
        ...overrides,
    };
}

function statusWithPlan(plan: PlanBranch = mockPlan()) {
    const history: HistoryFrame[] = [{ fen: BRANCH_ROOT_FEN, ply: 0, material: emptyMaterial }];
    for (let ply = 1; ply <= 11; ply++) {
        history.push({
            fen: ply === 11 ? PLY11_FEN : `ply-${ply}`,
            ply,
            san: ply % 2 === 1 ? 'e4' : 'c6',
            material: emptyMaterial,
        });
    }
    return mockPlayStatus({
        fen: `live-${history.length}`,
        history,
        plans: [plan],
        game: {
            ...mockPlayStatus().game,
            active_branch_id: 'main',
        },
    });
}

function playApi(): PlayApiClient {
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
        postPlanLegal: vi.fn(),
        postPlanCheck: vi.fn(),
        postPlanCoach: vi.fn(),
        postHint: vi.fn(),
        postPlanChat: vi.fn(),
        postBranchFork: vi.fn(),
        postBranchSwitch: vi.fn(),
        postBranchDelete: vi.fn(),
    } as PlayApiClient;
}

describe('planBranchToCheckResponse', () => {
    it('prefers plan row start_fen over branch-root JSON', () => {
        const plan = mockPlan({
            start_fen: PLY11_FEN,
            result_json: mockResultJson({ start_fen: BRANCH_ROOT_FEN }),
        });
        const parsed = planBranchToCheckResponse(plan);
        expect(parsed?.start_fen).toBe(PLY11_FEN);
    });
});

describe('MoveInspectPopover', () => {
    afterEach(() => cleanup());

    it('lists saved plans with badges and Back to live', () => {
        const anchor = document.createElement('button');
        document.body.appendChild(anchor);
        render(
            <MoveInspectPopover
                open
                anchorEl={anchor}
                ply={11}
                parentBranchId="main"
                branches={[]}
                plans={[mockPlan(), mockPlan({ id: 'plan-b', note: 'second idea', holds: 1, break_ply: null })]}
                selectedPlanId={null}
                onSelectPlan={vi.fn()}
                onShowMe={vi.fn()}
                onBackToList={vi.fn()}
                onBackToLive={vi.fn()}
                onForkFromHere={vi.fn()}
                onSwitchToFork={vi.fn()}
                onDeleteFork={vi.fn()}
            />,
        );
        expect(screen.getByTestId('saved-plan-list')).toBeInTheDocument();
        expect(screen.getByTestId('saved-plan-badge-plan-a')).toHaveTextContent('Breaks at ply 1');
        expect(screen.getByTestId('saved-plan-badge-plan-b')).toHaveTextContent('Holds');
        expect(screen.getByTestId('popover-back-to-live')).toBeInTheDocument();
    });

    it('invokes onShowMe when Show me is clicked on a saved plan', () => {
        const onShowMe = vi.fn();
        const anchor = document.createElement('button');
        document.body.appendChild(anchor);
        const plan = mockPlan();
        render(
            <MoveInspectPopover
                open
                anchorEl={anchor}
                ply={11}
                parentBranchId="main"
                branches={[]}
                plans={[plan]}
                selectedPlanId={plan.id}
                onSelectPlan={vi.fn()}
                onShowMe={onShowMe}
                onBackToList={vi.fn()}
                onBackToLive={vi.fn()}
                onForkFromHere={vi.fn()}
                onSwitchToFork={vi.fn()}
                onDeleteFork={vi.fn()}
            />,
        );
        fireEvent.click(screen.getByTestId('plan-show-me'));
        expect(onShowMe).toHaveBeenCalledWith(plan);
    });
});

describe('Saved plan integration on Play', () => {
    afterEach(() => cleanup());

    it('shows ply-0 amber dot, opens popover, and reopens from plan.start_fen', async () => {
        const plan = mockPlan({
            ply_index: 0,
            start_fen: BRANCH_ROOT_FEN,
            result_json: mockResultJson({ anchor_ply: 0, start_fen: BRANCH_ROOT_FEN }),
        });
        const history: HistoryFrame[] = [{ fen: BRANCH_ROOT_FEN, ply: 0, material: emptyMaterial }];
        history.push({
            fen: 'after-e4',
            ply: 1,
            san: 'e4',
            material: emptyMaterial,
        });
        const status = mockPlayStatus({
            fen: 'live-2',
            history,
            plans: [plan],
            game: { ...mockPlayStatus().game, active_branch_id: 'main' },
        });
        render(<Play {...status} api={playApi()} />);

        expect(screen.getByTestId('saved-plan-dot-0')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId('move-ply-0'));
        expect(screen.getByTestId('move-inspect-popover')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId(`saved-plan-item-${plan.id}`));
        await waitFor(() => expect(screen.getByTestId('saved-plan-card-plan-a')).toBeInTheDocument());
        await waitFor(() =>
            expect(screen.getByTestId('saved-plan-preview-pill')).toHaveTextContent('ply 0'),
        );
        const pill = screen.getByTestId('saved-plan-preview-pill');
        expect(pill.getAttribute('data-preview-fen')).toBe(BRANCH_ROOT_FEN);
    });

    it('shows amber dot, opens popover, and reopens from plan.start_fen', async () => {
        const plan = mockPlan();
        const status = statusWithPlan(plan);
        render(<Play {...status} api={playApi()} />);

        expect(screen.getByTestId('saved-plan-dot-11')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId('move-ply-11'));
        expect(screen.getByTestId('move-inspect-popover')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId(`saved-plan-item-${plan.id}`));
        await waitFor(() => expect(screen.getByTestId('saved-plan-card-plan-a')).toBeInTheDocument());
        await waitFor(() =>
            expect(screen.getByTestId('saved-plan-preview-pill')).toHaveTextContent('ply 11'),
        );
        const pill = screen.getByTestId('saved-plan-preview-pill');
        expect(pill.getAttribute('data-preview-fen')).toBe(PLY11_FEN);
        expect(pill.getAttribute('data-preview-fen')).not.toBe(BRANCH_ROOT_FEN);
    });

    it('clicking Show me on Play starts replay from plan.start_fen', async () => {
        const plan = mockPlan();
        const status = statusWithPlan(plan);
        render(<Play {...status} api={playApi()} />);

        fireEvent.click(screen.getByTestId('move-ply-11'));
        fireEvent.click(screen.getByTestId(`saved-plan-item-${plan.id}`));
        fireEvent.click(screen.getByTestId('plan-show-me'));

        await waitFor(() => {
            const pill = screen.queryByTestId('saved-plan-preview-pill');
            expect(pill).not.toBeInTheDocument();
        });
        await waitFor(() =>
            expect(screen.getByTestId('chess-board').textContent).toMatch(/Saved plan/),
        );
    });

    it('Show me replay starts from plan.start_fen', async () => {
        const { result } = renderHook(() => useShowMeReplay());
        const plan = mockPlan();
        const parsed = planBranchToCheckResponse(plan);
        expect(parsed).not.toBeNull();

        act(() => {
            result.current.startShowMe(parsed!.show_me.plan_frames, parsed!.show_me.refutation_frames, {
                anchorFen: plan.start_fen,
            });
        });

        await waitFor(() => {
            expect(result.current.showMe.previewState?.fen).toBe(PLY11_FEN);
        });
        expect(result.current.showMe.previewState?.fen).not.toBe(BRANCH_ROOT_FEN);
    });

    it('Back to live in popover clears preview and closes popover', async () => {
        const plan = mockPlan();
        const status = statusWithPlan(plan);
        render(<Play {...status} api={playApi()} />);

        fireEvent.click(screen.getByTestId('move-ply-11'));
        expect(screen.getByTestId('move-inspect-popover')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId('popover-back-to-live'));
        await waitFor(() => expect(screen.queryByTestId('move-inspect-popover')).not.toBeInTheDocument());
        expect(screen.queryByTestId('preview-pill')).not.toBeInTheDocument();
    });

    it('Escape clears preview and closes the popover', async () => {
        const plan = mockPlan();
        const status = statusWithPlan(plan);
        render(<Play {...status} api={playApi()} />);

        fireEvent.click(screen.getByTestId('move-ply-11'));
        expect(screen.getByTestId('move-inspect-popover')).toBeInTheDocument();
        fireEvent.keyDown(window, { key: 'Escape' });
        await waitFor(() => expect(screen.queryByTestId('move-inspect-popover')).not.toBeInTheDocument());
    });
});

describe('SavedPlanCard', () => {
    it('wires Show me to handler with parsed result', () => {
        const onShowMe = vi.fn();
        const plan = mockPlan();
        render(<SavedPlanCard plan={plan} onShowMe={onShowMe} />);
        fireEvent.click(screen.getByTestId('plan-show-me'));
        expect(onShowMe).toHaveBeenCalled();
        const [, parsed] = onShowMe.mock.calls[0]!;
        expect(parsed.start_fen).toBe(PLY11_FEN);
    });
});