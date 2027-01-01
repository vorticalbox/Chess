import TopMoveStrip from '@/components/play/TopMoveStrip';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import type { PlanBranch } from '@/types/play';
import type { ComponentProps } from 'react';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

function renderStrip(
    props: Partial<ComponentProps<typeof TopMoveStrip>> & {
        history?: ReturnType<typeof mockPlayStatus>['history'];
    } = {},
) {
    const history =
        props.history ??
        mockPlayStatus().history.concat([
            { fen: 'x', ply: 1, san: 'e4', material: emptyMaterial },
            { fen: 'y', ply: 2, san: 'e5', material: emptyMaterial },
        ]);
    return render(
        <TopMoveStrip
            history={history}
            activePly={2}
            livePly={2}
            activeBranchId="main"
            branches={[]}
            plans={[]}
            onSelectPly={vi.fn()}
            onBackToLive={vi.fn()}
            {...props}
        />,
    );
}

describe('TopMoveStrip', () => {
    afterEach(() => cleanup());

    it('selects preview ply on move click', () => {
        const onSelect = vi.fn();
        renderStrip({ onSelectPly: onSelect });

        fireEvent.click(screen.getByTestId('move-ply-1'));
        expect(onSelect).toHaveBeenCalled();
        expect(onSelect.mock.calls[0]![0]).toBe(1);
        expect(onSelect.mock.calls[0]![1]).toBeInstanceOf(HTMLElement);
    });

    it('shows back to live when previewing', () => {
        renderStrip({
            history: mockPlayStatus().history,
            activePly: 0,
            livePly: 1,
        });
        expect(screen.getByTestId('back-to-live')).toBeInTheDocument();
    });

    it('shows amber dot when a saved plan matches ply and branch', () => {
        const plan: PlanBranch = {
            id: 'p1',
            game_id: 'g1',
            branch_id: 'main',
            ply_index: 1,
            start_fen: 'x',
            moves_uci_json: '[]',
            moves_san_json: '[]',
            note: 'idea',
            holds: 1,
            break_ply: null,
            result_json: '{}',
            created_at: '2026-01-01T00:00:00Z',
        };
        renderStrip({ plans: [plan] });
        expect(screen.getByTestId('saved-plan-dot-1')).toBeInTheDocument();
        expect(screen.queryByTestId('saved-plan-dot-2')).not.toBeInTheDocument();
    });

    it('shows amber dot and selects ply 0 for a start-position saved plan', () => {
        const onSelect = vi.fn();
        const plan: PlanBranch = {
            id: 'p0',
            game_id: 'g1',
            branch_id: 'main',
            ply_index: 0,
            start_fen: 'root-fen',
            moves_uci_json: '[]',
            moves_san_json: '[]',
            note: 'before first move',
            holds: 1,
            break_ply: null,
            result_json: '{}',
            created_at: '2026-01-01T00:00:00Z',
        };
        renderStrip({ plans: [plan], onSelectPly: onSelect, activePly: 2, livePly: 2 });

        expect(screen.getByTestId('saved-plan-dot-0')).toBeInTheDocument();
        fireEvent.click(screen.getByTestId('move-ply-0'));
        expect(onSelect).toHaveBeenCalled();
        expect(onSelect.mock.calls[0]![0]).toBe(0);
        expect(onSelect.mock.calls[0]![1]).toBeInstanceOf(HTMLElement);
    });

    it('hides amber dot for plans on another branch', () => {
        const plan: PlanBranch = {
            id: 'p1',
            game_id: 'g1',
            branch_id: 'fork-1',
            ply_index: 1,
            start_fen: 'x',
            moves_uci_json: '[]',
            moves_san_json: '[]',
            note: '',
            holds: 1,
            break_ply: null,
            result_json: '{}',
            created_at: '2026-01-01T00:00:00Z',
        };
        renderStrip({ plans: [plan], activeBranchId: 'main' });
        expect(screen.queryByTestId('saved-plan-dot-1')).not.toBeInTheDocument();
    });

    it('shows fork count badge on plies with existing forks', () => {
        renderStrip({
            branches: [
                {
                    game_id: 'g1',
                    id: 'fork-1',
                    parent_branch_id: 'main',
                    fork_ply: 1,
                    label: 'Alt',
                    start_fen: 'x',
                    root_moves_uci_json: '[]',
                    history_json: '[]',
                },
                {
                    game_id: 'g1',
                    id: 'fork-2',
                    parent_branch_id: 'main',
                    fork_ply: 1,
                    label: 'Alt 2',
                    start_fen: 'x',
                    root_moves_uci_json: '[]',
                    history_json: '[]',
                },
            ],
        });
        expect(screen.getByTestId('fork-count-1')).toHaveTextContent('⑂ 2');
    });
});