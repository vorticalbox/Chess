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
});