import ForkBanner from '@/components/play/ForkBanner';
import ForkBreadcrumbStrip from '@/components/play/ForkBreadcrumbStrip';
import TopMoveStrip from '@/components/play/TopMoveStrip';
import MoveInspectPopover from '@/components/play/MoveInspectPopover';
import Play from '@/pages/Play';
import type { PlayApiClient } from '@/lib/playApi';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import type { GameBranch, HistoryFrame, PlayStatus } from '@/types/play';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

function buildForkHistory(): HistoryFrame[] {
    const frames: HistoryFrame[] = [
        { fen: 'start', ply: 0, role: 'prefix', branch_id: 'main', material: emptyMaterial },
    ];
    for (let ply = 1; ply <= 6; ply++) {
        frames.push({
            fen: `fen-${ply}`,
            ply,
            san: ply % 2 === 1 ? 'e4' : 'e5',
            role: 'prefix',
            branch_id: 'main',
            material: emptyMaterial,
        });
    }
    frames.push({
        fen: 'fen-7',
        ply: 7,
        san: 'Na5',
        role: 'live',
        branch_id: 'fork-1',
        material: emptyMaterial,
    });
    return frames;
}

function forkBranches(): GameBranch[] {
    return [
        {
            game_id: 'g1',
            id: 'main',
            parent_branch_id: null,
            fork_ply: 0,
            label: 'Mainline',
            start_fen: 'start',
            root_moves_uci_json: '[]',
            history_json: '[]',
        },
        {
            game_id: 'g1',
            id: 'fork-1',
            parent_branch_id: 'main',
            fork_ply: 6,
            label: 'Try Na5',
            start_fen: 'fen-6',
            root_moves_uci_json: '[]',
            history_json: '[]',
        },
    ];
}

describe('ForkBanner', () => {
    afterEach(() => cleanup());

    it('renders sandbox fork banner text', () => {
        render(<ForkBanner activeLabel="Try Na5" />);
        expect(screen.getByTestId('sandbox-fork-banner')).toHaveTextContent(/sandbox fork/i);
        expect(screen.getByTestId('sandbox-fork-banner')).toHaveTextContent('Try Na5');
    });
});

describe('ForkBreadcrumbStrip', () => {
    afterEach(() => cleanup());

    it('shows muted prefix, return to mainline, and post-fork move', () => {
        render(
            <ForkBreadcrumbStrip
                history={buildForkHistory()}
                forkPly={6}
                activeBranchId="fork-1"
                activeBranchLabel="Try Na5"
                branches={forkBranches()}
                plans={[]}
                activePly={7}
                livePly={7}
                onSelectPly={vi.fn()}
                onBackToLive={vi.fn()}
                onReturnToMainline={vi.fn()}
                onSwitchBranch={vi.fn()}
            />,
        );
        expect(screen.getByTestId('fork-breadcrumb-strip')).toBeInTheDocument();
        expect(screen.getByTestId('return-to-mainline')).toBeInTheDocument();
        expect(screen.getByTestId('move-ply-7')).toHaveTextContent('Na5');
        expect(screen.getByTestId('move-ply-1').className).toMatch(/slate-500/);
    });
});

describe('MoveInspectPopover fork actions', () => {
    afterEach(() => cleanup());

    it('opens with zero saved plans and posts parent_branch_id on fork', () => {
        const onFork = vi.fn();
        const anchor = document.createElement('button');
        document.body.appendChild(anchor);
        render(
            <MoveInspectPopover
                open
                anchorEl={anchor}
                ply={6}
                parentBranchId="main"
                branches={forkBranches()}
                plans={[]}
                selectedPlanId={null}
                onSelectPlan={vi.fn()}
                onShowMe={vi.fn()}
                onBackToList={vi.fn()}
                onBackToLive={vi.fn()}
                onForkFromHere={onFork}
                onSwitchToFork={vi.fn()}
                onDeleteFork={vi.fn()}
            />,
        );
        expect(screen.getByTestId('move-inspect-popover')).toBeInTheDocument();
        expect(screen.queryByTestId('saved-plan-list')).not.toBeInTheDocument();
        expect(screen.getByTestId('move-inspect-popover')).toHaveAttribute(
            'data-parent-branch-id',
            'main',
        );
        fireEvent.change(screen.getByTestId('fork-label-input'), { target: { value: 'Try Bd3' } });
        fireEvent.click(screen.getByTestId('fork-from-here'));
        expect(onFork).toHaveBeenCalledWith('Try Bd3');
    });

    function renderForkPopover(onForkFromHere: (label: string) => void | Promise<boolean>) {
        const anchor = document.createElement('button');
        document.body.appendChild(anchor);
        render(
            <MoveInspectPopover
                open
                anchorEl={anchor}
                ply={6}
                parentBranchId="main"
                branches={forkBranches()}
                plans={[]}
                selectedPlanId={null}
                onSelectPlan={vi.fn()}
                onShowMe={vi.fn()}
                onBackToList={vi.fn()}
                onBackToLive={vi.fn()}
                onForkFromHere={onForkFromHere}
                onSwitchToFork={vi.fn()}
                onDeleteFork={vi.fn()}
            />,
        );
        return anchor;
    }

    it('clears fork label input after a successful fork', async () => {
        const onFork = vi.fn(async () => true);
        renderForkPopover(onFork);
        const input = screen.getByTestId('fork-label-input') as HTMLInputElement;
        fireEvent.change(input, { target: { value: 'Try d4' } });
        fireEvent.click(screen.getByTestId('fork-from-here'));
        await waitFor(() => expect(onFork).toHaveBeenCalledWith('Try d4'));
        await waitFor(() => expect(input).toHaveValue(''));
    });

    it('retains fork label input when fork request fails', async () => {
        const onFork = vi.fn(async () => false);
        renderForkPopover(onFork);
        const input = screen.getByTestId('fork-label-input') as HTMLInputElement;
        fireEvent.change(input, { target: { value: 'Try d4' } });
        fireEvent.click(screen.getByTestId('fork-from-here'));
        await waitFor(() => expect(onFork).toHaveBeenCalledWith('Try d4'));
        expect(input).toHaveValue('Try d4');
    });
});

describe('Play sandbox fork UI', () => {
    afterEach(() => cleanup());

    it('shows banner and breadcrumb via TopMoveStrip when on a fork', () => {
        const status = mockPlayStatus({
            history: buildForkHistory(),
            fork_ply: 6,
            game: { ...mockPlayStatus().game, active_branch_id: 'fork-1' },
            branches: forkBranches(),
        });
        render(
            <TopMoveStrip
                history={status.history}
                activePly={7}
                livePly={7}
                activeBranchId="fork-1"
                branches={status.branches}
                forkPly={6}
                plans={[]}
                onSelectPly={vi.fn()}
                onBackToLive={vi.fn()}
                onReturnToMainline={vi.fn()}
                onSwitchBranch={vi.fn()}
            />,
        );
        expect(screen.getByTestId('fork-breadcrumb-strip')).toBeInTheDocument();
    });

    it('disables play controls when sandbox is finished', () => {
        const status = mockPlayStatus({
            sandbox_finished: true,
            undo_enabled: false,
            can_plan: false,
            can_offer_draw: false,
            can_hint: false,
            game: { ...mockPlayStatus().game, active_branch_id: 'fork-1' },
            branches: forkBranches(),
            fork_ply: 6,
            history: buildForkHistory(),
        });
        const api: PlayApiClient = {
            getGames: vi.fn(async () => ({ games: [] })),
            getPgn: vi.fn(async () => ''),
            getStatus: vi.fn(async () => status),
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
            postBranchSwitch: vi.fn(async () => status),
            postBranchDelete: vi.fn(),
        };
        render(<Play {...status} api={api} />);

        expect(screen.getByTestId('control-undo')).toBeDisabled();
        expect(screen.getByTestId('control-plan')).toBeDisabled();
        expect(screen.getByTestId('control-hint')).toBeDisabled();
        expect(screen.getByTestId('control-resign')).toBeDisabled();
        expect(screen.getByTestId('control-draw')).toBeDisabled();
        expect(screen.getByTestId('return-to-mainline')).toBeInTheDocument();
    });

    it('Return to Mainline triggers branch switch', async () => {
        const afterSwitch: PlayStatus = mockPlayStatus({
            generation: 2,
            game: { ...mockPlayStatus().game, active_branch_id: 'main' },
            branches: [forkBranches()[0]!],
        });
        const postBranchSwitch = vi.fn(async () => afterSwitch);
        const getStatus = vi.fn(async () => afterSwitch);
        const status = mockPlayStatus({
            generation: 1,
            history: buildForkHistory(),
            fork_ply: 6,
            game: { ...mockPlayStatus().game, active_branch_id: 'fork-1' },
            branches: forkBranches(),
        });
        const api: PlayApiClient = {
            getGames: vi.fn(async () => ({ games: [] })),
            getPgn: vi.fn(async () => ''),
            getStatus,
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
            postBranchSwitch,
            postBranchDelete: vi.fn(),
        };
        render(<Play {...status} api={api} />);

        fireEvent.click(screen.getByTestId('return-to-mainline'));
        await waitFor(() => expect(postBranchSwitch).toHaveBeenCalledWith(1, 'main'));
        await waitFor(() => expect(getStatus).toHaveBeenCalled());
    });
});