import { createPlayApi, readCsrfToken } from '@/lib/playApi';
import { describe, expect, it, vi } from 'vitest';

describe('playApi', () => {
    it('includes CSRF header and credentials on mutating POST', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () => JSON.stringify({ generation: 2, fen: 'x' }),
        })) as unknown as typeof fetch;

        document.head.innerHTML = '<meta name="csrf-token" content="test-csrf">';

        const api = createPlayApi(fetchMock, () => readCsrfToken());
        await api.postUndo(1);

        expect(fetchMock).toHaveBeenCalledWith(
            '/api/undo',
            expect.objectContaining({
                method: 'POST',
                credentials: 'same-origin',
                headers: expect.objectContaining({
                    'Content-Type': 'application/json',
                    'X-CSRF-TOKEN': 'test-csrf',
                }),
            }),
        );
    });

    it('includes CSRF on postPlanLegal and postPlanCheck', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () => JSON.stringify({ fen: 'x', ply_count: 0 }),
        })) as unknown as typeof fetch;

        document.head.innerHTML = '<meta name="csrf-token" content="csrf-plan">';

        const api = createPlayApi(fetchMock, () => readCsrfToken());
        await api.postPlanLegal(4, ['e2e4']);
        await api.postPlanCheck(4, ['e2e4'], 'note');

        const paths = vi.mocked(fetchMock).mock.calls.map((c) => c[0]);
        expect(paths).toContain('/api/plan/legal');
        expect(paths).toContain('/api/plan/check');

        for (const path of ['/api/plan/legal', '/api/plan/check'] as const) {
            const call = vi.mocked(fetchMock).mock.calls.find((c) => c[0] === path);
            expect(call?.[1]).toEqual(
                expect.objectContaining({
                    headers: expect.objectContaining({
                        'X-CSRF-TOKEN': 'csrf-plan',
                    }),
                }),
            );
        }

        const checkCall = vi.mocked(fetchMock).mock.calls.find((c) => c[0] === '/api/plan/check');
        const body = JSON.parse(String((checkCall?.[1] as RequestInit).body));
        expect(body).toEqual({ generation: 4, moves: ['e2e4'], note: 'note' });
    });

    it('posts games/load with game_id', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () => JSON.stringify({ generation: 2 }),
        })) as unknown as typeof fetch;

        const api = createPlayApi(fetchMock, () => 'token');
        await api.postLoadGame(3, 'abc-game');

        const call = vi.mocked(fetchMock).mock.calls[0];
        const body = JSON.parse(String((call?.[1] as RequestInit).body));
        expect(body).toEqual({ generation: 3, game_id: 'abc-game' });
    });

    it('includes CSRF on postPlanCoach and postHint', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () =>
                JSON.stringify({
                    level: 'nudge',
                    content: 'x',
                    fallback: false,
                    fallback_reason: '',
                    attempts: 1,
                    allow_answer: false,
                }),
        })) as unknown as typeof fetch;

        document.head.innerHTML = '<meta name="csrf-token" content="csrf-coach">';

        const api = createPlayApi(fetchMock, () => readCsrfToken());
        await api.postPlanCoach(2, 'plan-uuid', 'pointer', 'model-a');
        await api.postHint(2, { level: 2, model: 'model-b' });

        for (const path of ['/api/plan/coach', '/api/hint'] as const) {
            const call = vi.mocked(fetchMock).mock.calls.find((c) => c[0] === path);
            expect(call?.[1]).toEqual(
                expect.objectContaining({
                    credentials: 'same-origin',
                    headers: expect.objectContaining({
                        'X-CSRF-TOKEN': 'csrf-coach',
                    }),
                }),
            );
        }

        const coachBody = JSON.parse(
            String(vi.mocked(fetchMock).mock.calls.find((c) => c[0] === '/api/plan/coach')?.[1]?.body),
        );
        expect(coachBody).toEqual({
            generation: 2,
            plan_id: 'plan-uuid',
            level: 'pointer',
            model: 'model-a',
        });

        const hintBody = JSON.parse(
            String(vi.mocked(fetchMock).mock.calls.find((c) => c[0] === '/api/hint')?.[1]?.body),
        );
        expect(hintBody).toEqual({
            generation: 2,
            level: 2,
            reveal_answer: false,
            model: 'model-b',
        });
    });

    it('includes CSRF on postPlanChat', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () =>
                JSON.stringify({
                    content: 'Hi',
                    fallback: false,
                    fallback_reason: '',
                    attempts: 1,
                    allow_answer: false,
                }),
        })) as unknown as typeof fetch;

        document.head.innerHTML = '<meta name="csrf-token" content="csrf-chat">';

        const api = createPlayApi(fetchMock, () => readCsrfToken());
        await api.postPlanChat(5, 'fen-x', 'Hello', 'model-z', true);

        expect(fetchMock).toHaveBeenCalledWith(
            '/api/plan/chat',
            expect.objectContaining({
                method: 'POST',
                credentials: 'same-origin',
                headers: expect.objectContaining({
                    'X-CSRF-TOKEN': 'csrf-chat',
                }),
            }),
        );

        const body = JSON.parse(
            String(vi.mocked(fetchMock).mock.calls.find((c) => c[0] === '/api/plan/chat')?.[1]?.body),
        );
        expect(body).toEqual({
            generation: 5,
            fen: 'fen-x',
            message: 'Hello',
            model: 'model-z',
            reveal_answer: true,
        });
    });

    it('includes CSRF on branch fork, switch, and delete', async () => {
        const fetchMock = vi.fn(async () => ({
            ok: true,
            text: async () => JSON.stringify({ generation: 9, fen: 'x' }),
        })) as unknown as typeof fetch;

        document.head.innerHTML = '<meta name="csrf-token" content="csrf-branch">';

        const api = createPlayApi(fetchMock, () => readCsrfToken());
        await api.postBranchFork(3, 'main', 6, 'Try Na5');
        await api.postBranchSwitch(4, 'fork-1');
        await api.postBranchDelete(5, 'fork-2');

        for (const path of ['/api/branch/fork', '/api/branch/switch', '/api/branch/delete'] as const) {
            const call = vi.mocked(fetchMock).mock.calls.find((c) => c[0] === path);
            expect(call?.[1]).toEqual(
                expect.objectContaining({
                    credentials: 'same-origin',
                    headers: expect.objectContaining({
                        'X-CSRF-TOKEN': 'csrf-branch',
                    }),
                }),
            );
        }

        const forkBody = JSON.parse(
            String(vi.mocked(fetchMock).mock.calls.find((c) => c[0] === '/api/branch/fork')?.[1]?.body),
        );
        expect(forkBody).toEqual({
            generation: 3,
            parent_branch_id: 'main',
            ply_index: 6,
            label: 'Try Na5',
            seed_moves: [],
        });
    });
});