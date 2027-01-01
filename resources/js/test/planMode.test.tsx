import PlanningBanner from '@/components/play/PlanningBanner';
import PlanModePanel from '@/components/play/PlanModePanel';
import Play from '@/pages/Play';
import { canEnterPlan, usePlanMode } from '@/hooks/usePlanMode';
import { usePlaySession } from '@/hooks/usePlaySession';
import type { PlayApiClient } from '@/lib/playApi';
import { emptyMaterial, mockPlayStatus } from '@/test/fixtures/playStatus';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { PlanCheckResponse, PlanLegalResponse, PlayStatus } from '@/types/play';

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

function baseApi(overrides: Partial<PlayApiClient> = {}): PlayApiClient {
    return {
        getGames: vi.fn(async () => ({ games: [] })),
        getPgn: vi.fn(async () => ''),
        getStatus: vi.fn(),
        getProfile: vi.fn(),
        postMove: vi.fn(),
        postMoveCoach: vi.fn(),
        postNewGame: vi.fn(async () => mockPlayStatus({ generation: 10 })),
        postModel: vi.fn(),
        postLevel: vi.fn(),
        postUndo: vi.fn(async () => mockPlayStatus({ generation: 99 })),
        postResign: vi.fn(async () => mockPlayStatus({ generation: 11, status: 'completed' })),
        postDraw: vi.fn(),
        postLoadGame: vi.fn(async () => mockPlayStatus({ generation: 12 })),
        postPlanLegal: vi.fn(async () => legalResponse()),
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

async function waitForPlanReady() {
    await waitFor(() =>
        expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'false'),
    );
}

async function planMoveE4() {
    await waitForPlanReady();
    fireEvent.click(document.querySelector('[data-square="e2"]')!);
    fireEvent.click(document.querySelector('[data-square="e4"]')!);
    await waitFor(() =>
        expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'false'),
    );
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

describe('generation change vs coach refresh', () => {
    afterEach(() => cleanup());

    function PlanRefreshHarness({ api }: { api: PlayApiClient }) {
        const session = usePlaySession({
            initial: mockPlayStatus({ generation: 7, can_plan: true }),
            api,
        });
        const plan = usePlanMode({
            api,
            getLiveGeneration: () => session.generationRef.current,
            startFen: mockPlayStatus().fen,
        });
        return (
            <div>
                <button type="button" data-testid="enter-plan" onClick={() => plan.enterPlan()}>
                    Enter
                </button>
                <button
                    type="button"
                    data-testid="refresh-status"
                    onClick={() => void session.refreshStatus()}
                >
                    Refresh
                </button>
                {plan.planMode?.active ? <span data-testid="plan-active">yes</span> : null}
            </div>
        );
    }

    it('keeps plan active when refresh returns the same generation', async () => {
        const statusWithCoach: PlayStatus = mockPlayStatus({
            generation: 7,
            coaching_cards: [{ ply_index: 1, kind: 'coach', content: 'Nice.' }],
        });
        const api = baseApi({
            postPlanLegal: vi.fn(async () => legalResponse()),
            getStatus: vi.fn(async () => statusWithCoach),
        });
        render(<PlanRefreshHarness api={api} />);
        fireEvent.click(screen.getByTestId('enter-plan'));
        await waitFor(() => expect(screen.getByTestId('plan-active')).toBeInTheDocument());
        fireEvent.click(screen.getByTestId('refresh-status'));
        await waitFor(() => expect(api.getStatus).toHaveBeenCalled());
        expect(screen.getByTestId('plan-active')).toBeInTheDocument();
    });
});

describe('Play plan integration', () => {
    afterEach(() => cleanup());

    it('shows planning banner and never calls postMove', async () => {
        const api = baseApi({
            postPlanLegal: vi.fn(async () => legalResponse()),
        });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => expect(screen.getByTestId('planning-banner')).toBeInTheDocument());
        fireEvent.click(screen.getByTestId('plan-cancel'));
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());
        expect(api.postMove).not.toHaveBeenCalled();
    });

    it('renders server plan material on captured strips while planning', async () => {
        const planMaterial = {
            ...emptyMaterial,
            white_captured: ['Q'],
            black_captured: [],
        };
        const api = baseApi({
            postPlanLegal: vi.fn(async () => legalResponse({ material: planMaterial })),
        });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => screen.getByTestId('planning-banner'));
        expect(screen.getByTestId('captured-player').textContent).toContain('♕');
    });

    it('shows eight_plies stop reason in Play flow', async () => {
        const api = baseApi({
            postPlanLegal: vi.fn(async (_g, moves) =>
                legalResponse({
                    san_list: moves.map(() => 'e4'),
                    ...(moves.length >= 8
                        ? { legal_moves: {}, ply_count: 8 }
                        : {
                              legal_moves: { e2: [{ to: 'e4', uci: 'e2e4' }] },
                              ply_count: moves.length,
                          }),
                }),
            ),
        });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => expect(screen.queryByTestId('plan-stop-reason')).not.toBeInTheDocument());
        for (let i = 0; i < 8; i += 1) {
            await planMoveE4();
            await waitFor(() => expect(api.postPlanLegal).toHaveBeenCalledTimes(i + 2));
        }
        await waitFor(() =>
            expect(screen.getByTestId('plan-stop-reason')).toHaveTextContent('8 plies'),
        );
    });

    it('shows game_over stop reason in Play flow', async () => {
        const api = baseApi({
            postPlanLegal: vi.fn(async (_g, moves) => {
                if (moves.length >= 1) {
                    return legalResponse({
                        ply_count: 1,
                        is_game_over: true,
                        termination: 'checkmate',
                        legal_moves: {},
                    });
                }
                return legalResponse();
            }),
        });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => screen.getByTestId('planning-banner'));
        await planMoveE4();
        await waitFor(() =>
            expect(screen.getByTestId('plan-stop-reason')).toHaveTextContent('checkmate'),
        );
    });

    it('ignores Undo, Done, and board while plan legal is in flight', async () => {
        let resolveLegal!: (value: PlanLegalResponse) => void;
        const postPlanLegal = vi.fn(
            () =>
                new Promise<PlanLegalResponse>((res) => {
                    resolveLegal = res;
                }),
        );
        const api = baseApi({ postPlanLegal });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() =>
            expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'true'),
        );
        expect(screen.getByTestId('plan-undo')).toBeDisabled();
        expect(screen.getByTestId('plan-done')).toBeDisabled();
        await act(async () => {
            resolveLegal(legalResponse());
        });
        await waitForPlanReady();

        let resolveBusy!: (value: PlanLegalResponse) => void;
        postPlanLegal.mockImplementationOnce(
            () =>
                new Promise<PlanLegalResponse>((res) => {
                    resolveBusy = res;
                }),
        );
        fireEvent.click(document.querySelector('[data-square="e2"]')!);
        fireEvent.click(document.querySelector('[data-square="e4"]')!);
        await waitFor(() =>
            expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'true'),
        );
        expect(screen.getByTestId('plan-undo')).toBeDisabled();
        fireEvent.click(screen.getByTestId('plan-done'));
        fireEvent.click(screen.getByTestId('plan-undo'));
        expect(postPlanLegal).toHaveBeenCalledTimes(2);
        await act(async () => {
            resolveBusy(legalResponse({ ply_count: 1 }));
        });
    });

    it('clears planning on live undo, resign, and load', async () => {
        const api = baseApi({
            postPlanLegal: vi.fn(async () => legalResponse()),
        });
        const { rerender } = render(
            <Play {...mockPlayStatus({ can_plan: true, undo_enabled: true })} api={api} />,
        );
        const enter = async () => {
            fireEvent.click(screen.getByTestId('control-plan'));
            await waitFor(() => screen.getByTestId('planning-banner'));
        };
        await enter();
        fireEvent.click(screen.getByTestId('control-undo'));
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());

        rerender(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        await enter();
        fireEvent.click(screen.getByTestId('control-resign'));
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());

        rerender(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        await enter();
        fireEvent.click(screen.getByTestId('control-new'));
        const confirm = await screen.findByTestId('new-game-confirm');
        fireEvent.click(confirm);
        await waitFor(() => expect(screen.queryByTestId('planning-banner')).not.toBeInTheDocument());
    });

    it('shows the start-position saved-plan dot after plan check refreshes status', async () => {
        const plan = {
            id: 'plan-start',
            game_id: 'game-1',
            branch_id: 'main',
            ply_index: 0,
            start_fen: mockPlayStatus().fen,
            moves_uci_json: '["e2e4"]',
            moves_san_json: '["e4"]',
            note: 'claim the center',
            holds: 1,
            break_ply: null,
            result_json: '{}',
            created_at: '2026-01-01T00:00:00Z',
        };
        const postPlanCheck = vi.fn(async () => ({
            plan_id: 'plan-start',
            anchor_ply: 0,
            start_fen: mockPlayStatus().fen,
            human_color: 'white' as const,
            note: 'claim the center',
            holds: true,
            break_ply: null,
            break_kind: null,
            opponent_had_better: false,
            summary: 'holds',
            plies: [],
            move_verdicts: ['1. e4 — Best'],
            show_me: { plan_frames: [], refutation_frames: [] },
        }));
        const getStatus = vi.fn(async () => mockPlayStatus({ can_plan: true, plans: [plan] }));
        const postPlanLegal = vi.fn(async (_g: number, moves: string[]) =>
            legalResponse({
                ply_count: moves.length,
                san_list: moves.length ? ['e4'] : [],
            }),
        );
        const api = baseApi({ postPlanLegal, postPlanCheck, getStatus });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        expect(screen.queryByTestId('saved-plan-dot-0')).not.toBeInTheDocument();
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => screen.getByTestId('planning-banner'));
        await planMoveE4();
        fireEvent.click(screen.getByTestId('plan-done'));
        await waitFor(() => expect(getStatus).toHaveBeenCalled());
        expect(await screen.findByTestId('saved-plan-dot-0')).toBeInTheDocument();
    });

    it('ignores delayed plan check after resign', async () => {
        let resolveCheck!: (v: PlanCheckResponse) => void;
        const postPlanCheck = vi.fn(
            () =>
                new Promise<PlanCheckResponse>((res) => {
                    resolveCheck = res;
                }),
        );
        const postPlanLegal = vi.fn(async (_g, moves) =>
            legalResponse({
                ply_count: moves.length,
                san_list: moves.length ? ['e4'] : [],
            }),
        );
        const api = baseApi({ postPlanLegal, postPlanCheck });
        render(<Play {...mockPlayStatus({ can_plan: true })} api={api} />);
        fireEvent.click(screen.getByTestId('control-plan'));
        await waitFor(() => screen.getByTestId('planning-banner'));
        await planMoveE4();
        await waitFor(() => expect(screen.getByTestId('plan-done')).toBeEnabled());
        fireEvent.click(screen.getByTestId('plan-done'));
        await waitFor(() =>
            expect(screen.getByTestId('plan-mode-panel')).toHaveAttribute('data-busy', 'true'),
        );
        fireEvent.click(screen.getByTestId('control-resign'));
        await waitFor(() => expect(api.postResign).toHaveBeenCalled());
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
                move_verdicts: ['late verdict'],
                show_me: { plan_frames: [], refutation_frames: [] },
            });
        });
        expect(screen.queryByTestId('plan-verdict-card')).not.toBeInTheDocument();
    });
});