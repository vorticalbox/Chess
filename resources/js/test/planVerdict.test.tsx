import PlanVerdictCard from '@/components/play/PlanVerdictCard';
import type { PlanCheckResponse } from '@/types/play';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

function mockPlanResult(overrides: Partial<PlanCheckResponse> = {}): PlanCheckResponse {
    return {
        plan_id: 'plan-1',
        anchor_ply: 2,
        start_fen: 'fen',
        human_color: 'white',
        note: '',
        holds: false,
        break_ply: 0,
        break_kind: 'player_blunder',
        opponent_had_better: false,
        summary: 'Plan breaks early.',
        plies: [],
        move_verdicts: ['1. e4 — Good', '1... e5 — Reasonable'],
        show_me: {
            plan_frames: [{ uci: 'e2e4', san: 'e4', from: 'e2', to: 'e4', fen: 'x', check_square: '' }],
            refutation_frames: [],
        },
        ...overrides,
    };
}

describe('PlanVerdictCard', () => {
    afterEach(() => cleanup());

    it('renders move_verdicts list', () => {
        render(<PlanVerdictCard result={mockPlanResult()} />);
        const list = screen.getByTestId('plan-move-verdicts');
        expect(list).toHaveTextContent('1. e4 — Good');
        expect(list).toHaveTextContent('1... e5 — Reasonable');
    });

    it('shows Show me when break_ply is set and frames exist', () => {
        const onShowMe = vi.fn();
        render(<PlanVerdictCard result={mockPlanResult()} onShowMe={onShowMe} />);
        fireEvent.click(screen.getByTestId('plan-show-me'));
        expect(onShowMe).toHaveBeenCalled();
    });

    it('hides Show me when holds with no break', () => {
        render(
            <PlanVerdictCard
                result={mockPlanResult({ holds: true, break_ply: null, show_me: { plan_frames: [], refutation_frames: [] } })}
                onShowMe={vi.fn()}
            />,
        );
        expect(screen.queryByTestId('plan-show-me')).not.toBeInTheDocument();
    });
});