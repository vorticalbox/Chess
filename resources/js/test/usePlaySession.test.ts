import { usePlaySession } from '@/hooks/usePlaySession';
import type { PlayApiClient } from '@/lib/playApi';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import type { MoveResponse, PlayStatus } from '@/types/play';
import { act, renderHook, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

describe('usePlaySession', () => {
    it('refreshes status after move coach succeeds so coaching cards update', async () => {
        const afterMove = mockPlayStatus({
            generation: 2,
            coaching_cards: [{ ply_index: 1, kind: 'move_grade', grade_code: 'good' }],
        });
        const afterCoach = mockPlayStatus({
            generation: 2,
            coaching_cards: [
                { ply_index: 1, kind: 'move_grade', grade_code: 'good' },
                {
                    ply_index: 1,
                    kind: 'coach',
                    content: 'You centralized the knight.',
                    fallback: false,
                },
            ],
        });

        const moveResponse: MoveResponse = {
            grade: { code: 'good', label: 'Good', loss_cp: 12, ply: 1 },
            status: afterMove,
        };

        const getStatus = vi.fn(async (): Promise<PlayStatus> => afterCoach);
        const postMoveCoach = vi.fn(async () => undefined);
        const postMove = vi.fn(async () => moveResponse);

        const api: PlayApiClient = {
            getStatus,
            getGames: vi.fn(),
            getProfile: vi.fn(),
            getPgn: vi.fn(),
            postNewGame: vi.fn(),
            postModel: vi.fn(),
            postLevel: vi.fn(),
            postMove,
            postMoveCoach,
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
        };

        const { result } = renderHook(() => usePlaySession({ initial: mockPlayStatus(), api }));

        await act(async () => {
            result.current.submitMove('e2e4');
        });

        await waitFor(() => {
            expect(postMoveCoach).toHaveBeenCalledWith(2, 1);
        });
        await waitFor(() => {
            expect(getStatus).toHaveBeenCalled();
        });
        await waitFor(() => {
            expect(result.current.liveState.coaching_cards).toHaveLength(2);
            expect(result.current.liveState.coaching_cards[1]?.content).toBe(
                'You centralized the knight.',
            );
        });
    });
});