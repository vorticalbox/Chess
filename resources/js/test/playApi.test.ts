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