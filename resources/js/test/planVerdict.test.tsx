import PlanVerdictCard from '@/components/play/PlanVerdictCard';
import type { CoachRailPlanCoachEntry, PlanCheckResponse } from '@/types/play';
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

const coachStep: CoachRailPlanCoachEntry = {
    source: 'chat',
    id: 7,
    plan_id: 'plan-1',
    level: 'nudge',
    content: 'That knight is hanging.',
    fallback: true,
    fallback_reason: 'offline',
    branch_id: 'main',
    ply_index: 2,
    fen: 'fen',
};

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

    it('calls onCoachLevel for Nudge, Pointer, and Answer', () => {
        const onCoachLevel = vi.fn();
        render(<PlanVerdictCard result={mockPlanResult()} onCoachLevel={onCoachLevel} />);
        fireEvent.click(screen.getByTestId('plan-coach-nudge'));
        fireEvent.click(screen.getByTestId('plan-coach-pointer'));
        fireEvent.click(screen.getByTestId('plan-coach-answer'));
        expect(onCoachLevel).toHaveBeenCalledTimes(3);
        expect(onCoachLevel).toHaveBeenNthCalledWith(1, 'nudge');
        expect(onCoachLevel).toHaveBeenNthCalledWith(2, 'pointer');
        expect(onCoachLevel).toHaveBeenNthCalledWith(3, 'answer');
    });

    it('stacks coach steps with fallback badge', () => {
        render(<PlanVerdictCard result={mockPlanResult()} coachSteps={[coachStep]} />);
        expect(screen.getByTestId('plan-coach-step-nudge')).toHaveTextContent('That knight is hanging.');
        expect(screen.getByTestId('fallback-badge')).toHaveTextContent('offline');
    });
});