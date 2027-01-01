import type {
    DrawResponse,
    GamesListResponse,
    HintResponse,
    MoveResponse,
    PlanCheckResponse,
    PlanCoachLevel,
    PlanChatResponse,
    PlanCoachResponse,
    PlanLegalResponse,
    PlayStatus,
    ProfileResponse,
} from '@/types/play';

export class PlayApiError extends Error {
    readonly status: number;
    readonly body: unknown;

    constructor(message: string, status: number, body: unknown) {
        super(message);
        this.name = 'PlayApiError';
        this.status = status;
        this.body = body;
    }
}

export function readCsrfToken(doc: Document = document): string {
    const meta = doc.querySelector('meta[name="csrf-token"]');
    return meta?.getAttribute('content')?.trim() ?? '';
}

export function shouldAcceptStatus(currentGeneration: number, incomingGeneration: number): boolean {
    return incomingGeneration >= currentGeneration;
}

export type PlayApiClient = {
    getStatus: () => Promise<PlayStatus>;
    getGames: () => Promise<GamesListResponse>;
    getProfile: () => Promise<ProfileResponse>;
    getPgn: () => Promise<string>;
    postNewGame: (generation: number, color: 'white' | 'black', level: string) => Promise<PlayStatus>;
    postModel: (generation: number, model: string) => Promise<PlayStatus>;
    postLevel: (generation: number, level: string) => Promise<PlayStatus>;
    postMove: (generation: number, uci: string) => Promise<MoveResponse>;
    postMoveCoach: (generation: number, ply: number) => Promise<void>;
    postUndo: (generation: number) => Promise<PlayStatus>;
    postResign: (generation: number) => Promise<PlayStatus>;
    postDraw: (generation: number) => Promise<DrawResponse>;
    postLoadGame: (generation: number, gameId: string) => Promise<PlayStatus>;
    postPlanLegal: (generation: number, moves: string[]) => Promise<PlanLegalResponse>;
    postPlanCheck: (
        generation: number,
        moves: string[],
        note?: string,
    ) => Promise<PlanCheckResponse>;
    postPlanCoach: (
        generation: number,
        planId: string,
        level: PlanCoachLevel,
        model?: string,
    ) => Promise<PlanCoachResponse>;
    postHint: (
        generation: number,
        options: { level?: 1 | 2 | 3; revealAnswer?: boolean; model?: string },
    ) => Promise<HintResponse>;
    postPlanChat: (
        generation: number,
        fen: string,
        message: string,
        model?: string,
        revealAnswer?: boolean,
    ) => Promise<PlanChatResponse>;
    postBranchFork: (
        generation: number,
        parentBranchId: string,
        plyIndex: number,
        label?: string,
        seedMoves?: string[],
    ) => Promise<PlayStatus>;
    postBranchSwitch: (generation: number, branchId: string) => Promise<PlayStatus>;
    postBranchDelete: (generation: number, branchId: string) => Promise<PlayStatus>;
};

type FetchFn = typeof fetch;

function parseJsonBody(text: string): unknown {
    if (!text) {
        return null;
    }
    try {
        return JSON.parse(text) as unknown;
    } catch {
        return text;
    }
}

export function createPlayApi(
    fetchImpl: FetchFn = fetch,
    csrfReader: () => string = () => readCsrfToken(),
): PlayApiClient {
    const jsonGet = async <T>(path: string): Promise<T> => {
        const res = await fetchImpl(path, {
            method: 'GET',
            credentials: 'same-origin',
            headers: { Accept: 'application/json' },
        });
        const text = await res.text();
        const body = parseJsonBody(text);
        if (!res.ok) {
            throw new PlayApiError(`GET ${path} failed`, res.status, body);
        }
        return body as T;
    };

    const jsonPost = async <T>(path: string, payload: unknown): Promise<T> => {
        const token = csrfReader();
        const res = await fetchImpl(path, {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                ...(token ? { 'X-CSRF-TOKEN': token } : {}),
            },
            body: JSON.stringify(payload),
        });
        const text = await res.text();
        const body = parseJsonBody(text);
        if (!res.ok) {
            throw new PlayApiError(`POST ${path} failed`, res.status, body);
        }
        return body as T;
    };

    return {
        getStatus: () => jsonGet<PlayStatus>('/api/status'),
        getGames: () => jsonGet<GamesListResponse>('/api/games'),
        getProfile: () => jsonGet<ProfileResponse>('/api/profile'),
        getPgn: async () => {
            const res = await fetchImpl('/api/pgn', {
                method: 'GET',
                credentials: 'same-origin',
            });
            const text = await res.text();
            if (!res.ok) {
                throw new PlayApiError('GET /api/pgn failed', res.status, text);
            }
            return text;
        },
        postNewGame: (generation, color, level) =>
            jsonPost<PlayStatus>('/api/new_game', { generation, color, level }),
        postModel: (generation, model) => jsonPost<PlayStatus>('/api/model', { generation, model }),
        postLevel: (generation, level) => jsonPost<PlayStatus>('/api/level', { generation, level }),
        postMove: (generation, uci) => jsonPost<MoveResponse>('/api/move', { generation, uci }),
        postMoveCoach: async (generation, ply) => {
            await jsonPost<unknown>('/api/move/coach', { generation, ply });
        },
        postUndo: (generation) => jsonPost<PlayStatus>('/api/undo', { generation }),
        postResign: (generation) => jsonPost<PlayStatus>('/api/resign', { generation }),
        postDraw: (generation) => jsonPost<DrawResponse>('/api/draw', { generation }),
        postLoadGame: (generation, gameId) =>
            jsonPost<PlayStatus>('/api/games/load', { generation, game_id: gameId }),
        postPlanLegal: (generation, moves) =>
            jsonPost<PlanLegalResponse>('/api/plan/legal', { generation, moves }),
        postPlanCheck: (generation, moves, note) =>
            jsonPost<PlanCheckResponse>('/api/plan/check', { generation, moves, note: note ?? '' }),
        postPlanCoach: (generation, planId, level, model) =>
            jsonPost<PlanCoachResponse>('/api/plan/coach', {
                generation,
                plan_id: planId,
                level,
                model: model ?? '',
            }),
        postHint: (generation, options) => {
            const reveal = options.revealAnswer === true;
            return jsonPost<HintResponse>('/api/hint', {
                generation,
                level: reveal ? 0 : (options.level ?? 1),
                reveal_answer: reveal,
                model: options.model ?? '',
            });
        },
        postPlanChat: (generation, fen, message, model, revealAnswer) =>
            jsonPost<PlanChatResponse>('/api/plan/chat', {
                generation,
                fen,
                message,
                model: model ?? '',
                reveal_answer: revealAnswer === true,
            }),
        postBranchFork: (generation, parentBranchId, plyIndex, label, seedMoves) =>
            jsonPost<PlayStatus>('/api/branch/fork', {
                generation,
                parent_branch_id: parentBranchId,
                ply_index: plyIndex,
                label: label ?? '',
                seed_moves: seedMoves ?? [],
            }),
        postBranchSwitch: (generation, branchId) =>
            jsonPost<PlayStatus>('/api/branch/switch', { generation, branch_id: branchId }),
        postBranchDelete: (generation, branchId) =>
            jsonPost<PlayStatus>('/api/branch/delete', { generation, branch_id: branchId }),
    };
}

export const playApi = createPlayApi();