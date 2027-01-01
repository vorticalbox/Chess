import PlanningBanner from '@/components/play/PlanningBanner';
import PlanModePanel from '@/components/play/PlanModePanel';
import Play from '@/pages/Play';
import { canEnterPlan, usePlanMode } from '@/hooks/usePlanMode';
import type { PlayApiClient } from '@/lib/playApi';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import CapturedPieces from '@/components/play/CapturedPieces';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { PlanCheckResponse, PlanLegalResponse } from '@/types/play';

function legalResponse(overrides: Partial<PlanLegalResponse> = {}): PlanLegalResponse {
    return {
        fen: mockPlayStatus().fen,
        turn: 'white',
        check_square: '',
        legal_moves: { e2: [{ to: 'e4', uci: 'e2e4' }] },
        ply_count: 0,
        san_list: [],
        is_game_over: false,
        termination: '',
        material: emptyMaterial,
        ...overrides,
    };
}

describe('canEnterPlan', () => {
    it('prefers server can_plan when present', () => {
        expect(canEnterPlan({ status: 'active', can_plan: false, legal_moves: { e2: [] } })).toBe(
            false,
        );
        expect(canEnterPlan({ status: 'active', can_plan: true, legal_moves: {} })).toBe(true);
    });

    it('falls back to active + non-empty legal_moves', () => {
        expect(canEnterPlan({ status: 'active', legal_moves: {} })).toBe(false);
        expect(canEnterPlan({ status: 'active', legal_moves: { e2: [{ to: 'e4', uci: 'e2e4' }] } })).toBe(
            true,
        );
    });
});

describe('PlanningBanner stop copy', () => {
    afterEach(() => cleanup());

    it('shows eight_plies message', () => {
        render(<PlanningBanner stopReason="eight_plies" />);
        expect(screen.getByTestId('plan-stop-reason')).toHaveTextContent('8 plies');
    });

    it('shows game_over message with termination', () => {
        render(<PlanningBanner stopReason="game_over" termination="checkmate" />);
        expect(screen.getByTestId('plan-stop-reason')).toHaveTextContent('checkmate');
    });
});

describe('PlanModePanel', () => {
    afterEach(() => cleanup());

    it('disables Done at zero plies', () => {
        render(
            <PlanModePanel
                note=""
                plyCount={0}
                busy={false}
                onNoteChange={vi.fn()}
                onUndo={vi.fn()}
                onDone={vi.fn()}
                onCancel={vi.fn()}
            />,
        );
        expect(screen.getByTestId('plan-done')).toBeDisabled();
    });

    it('enables Done at one ply', () => {
        render(
            <PlanModePanel
                note=""
                plyCount={1}
                busy={false}
                onNoteChange={vi.fn()}
                onUndo={vi.fn()}
                onDone={vi.fn()}
                onCancel={vi.fn()}
            />,
        );
        expect(screen.getByTestId('plan-done')).toBeEnabled();
    });

    it('disables Undo and Done while busy', () => {
        render(
            <PlanModePanel
                note=""
                plyCount={2}
                busy
                onNoteChange={vi.fn()}
                onUndo={vi.fn()}
                onDone={vi.fn()}
                onCancel={vi.fn()}
            />,
        );
        expect(screen.getByTestId('plan-undo')).toBeDisabled();
        expect(screen.getByTestId('plan-done')).toBeDisabled();
    });
});

describe('plan material on captured strips', () => {
    afterEach(() => cleanup());

    it('renders server plan material without client counting', () => {
        const material = {
            ...emptyMaterial,
            white_captured: ['Q'],
            black_captured: ['n'],
        };
        const { container } = render(
            <CapturedPieces material={material} humanColor="white" side="player" />,
        );
        expect(container.textContent).toContain('♕');
    });
});

describe('usePlanMode', () => {
    afterEach(() => cleanup());

    it('enters plan via postPlanLegal with empty moves', async () => {
        const postPlanLegal = vi.fn(async () => legalResponse());
        const api = { postPlanLegal, postPlanCheck: vi.fn() } as unknown as PlayApiClient;
        const { result } = renderHook(() =>
            usePlanMode({
                api,
                getLiveGeneration: () => 3,
                startFen: mockPlayStatus().fen,
            }),
        );

        await act(async () => {
            result.current.enterPlan();
        });

        await waitFor(() => expect(result.current.planMode?.active).toBe(true));
        expect(postPlanLegal).toHaveBeenCalledWith(3, []);
    });

    it('ignores stale check response after invalidate', async () => {
        let gen = 5;
        let resolveCheck!: (v: PlanCheckResponse) => void;
        const postPlanCheck = vi.fn(
            () =>
                new Promise<PlanCheckResponse>((res) => {
                    resolveCheck = res;
                }),
        );
        const postPlanLegal = vi.fn(async (_g: number, moves: string[]) =>
            legalResponse({ ply_count: moves.length }),
        );
        const api = { postPlanLegal, postPlanCheck } as unknown as PlayApiClient;
        const { result } = renderHook(() =>
            usePlanMode({
                api,
                getLiveGeneration: () => gen,
                startFen: mockPlayStatus().fen,
            }),
        );

        await act(async () => {
            result.current.enterPlan();
        });
        await waitFor(() => expect(result.current.planMode?.busy).toBe(false));

        await act(async () => {
            result.current.stepMove('e2e4', 'e2', 'e4');
        });
        await waitFor(() => expect(result.current.planMode?.ply_count).toBe(1));

        await act(async () => {
            result.current.submitDone();
        });
        expect(result.current.planMode?.busy).toBe(true);

        await act(async () => {
            gen = 6;
            result.current.invalidate();
        });

        await act(async () => {
            resolveCheck({
                plan_id: 'late',
                anchor_ply: 0,
                start_fen: '',
                human_color: 'white',
                note: '',
                holds: false,
                break_ply: 0,
                break_kind: null,
                opponent_had_better: false,
                summary: 'late',
                plies: [],
                move_verdicts: [],
                show_me: { plan_frames: [], refutation_frames: [] },
            });
        });

        expect(result.current.planResult).toBeNull();
    });
});

describe('Play plan integration', () => {
    afterEach(() => cleanup());

    function buildApi(overrides: Partial<PlayApiClient> = {}) {
        const postMove = vi.fn();
        const postPlanLegal = vi.fn(async (_g: number, moves: string[]) => {
            if (moves.length >= 8) {
                return legalResponse({
                    ply_count: 8,
                    san_list: moves.map(() => 'x'),
                    is_game_over: false,
                });
            }
            if (moves.length === 9) {
                return legalResponse({ ply_count: 9, is_game_over: true, termination: 'checkmate' });
            }
            return legalResponse({
                ply_count: moves.length,
                san_list: moves.map(() => 'e4'),
                material: {
                    ...emptyMaterial,
                    white_captured: ['p'],
                    black_captured: [],
                },
            });
        });
        const postPlanCheck = vi.fn(
            async (): Promise<PlanCheckResponse> => ({
                plan_id: 'p1',
                anchor_ply: 0,
                start_fen: mockPlayStatus().fen,
                human_color: 'white',
                note: '',
                holds: true,
                break_ply: null,
                break_kind: null,
                opponent_had_better: false,
                summary: 'Solid plan.',
                plies: [],
                move_verdicts: ['ok'],
                show_me: { plan_frames: [], refutation_frames: [] },
            }),
        );
        const postUndo = vi.fn(async () => mockPlayStatus({ generation: 99 }));
        return {
            getGames: vi.fn(async () => ({ games: [] })),
            getPgn: vi.fn(async () => ''),
            getStatus: vi.fn(),
            getProfile: vi.fn(),
            postMove,
            postMoveCoach: vi.fn(),
            postNewGame: vi.fn(async () => mockPlayStatus({ generation: 10 })),
            postModel: vi.fn(),
            postLevel: vi.fn(),
            postUndo,
            postResign: vi.fn(async () => mockPlayStatus({ generation: 11 })),
            postDraw: vi.fn(),
            postLoadGame: vi.fn(async () => mockPlayStatus({ generation: 12 })),
            postPlanLegal,
            postPlanCheck,
            ...overrides,
        } as PlayApiClient;
    }

    it('shows planning banner and never calls postMove while stepping', async () => {
        const api = buildApi();
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);

        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => expect(screen.getByTestId('planning-banner')).toBeInTheDocument());

        fireEvent.click(screen.getByTestId('plan-cancel'));
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());

        expect(api.postMove).not.toHaveBeenCalled();
        expect(api.postPlanLegal).toHaveBeenCalled();
    });

    it('clears planning on live undo', async () => {
        const api = buildApi();
        render(<Play {...mockPlayStatus({ can_plan: true, undo_enabled: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => screen.getByTestId('planning-banner'));

        fireEvent.click(screen.getByTestId('control-undo'));
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());
    });
});