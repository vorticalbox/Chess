import type { MaterialSnapshot, PlayStatus } from '@/types/play';

const START_FEN = 'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';

export const emptyMaterial: MaterialSnapshot = {
    white_captured: [],
    black_captured: [],
    white_material: 39,
    black_material: 39,
    white_delta: 0,
    black_delta: 0,
    material_delta: 0,
};

export function mockPlayStatus(overrides: Partial<PlayStatus> = {}): PlayStatus {
    return {
        fen: START_FEN,
        generation: 1,
        allow_answer: false,
        legal_moves: {
            e2: [{ to: 'e4', uci: 'e2e4' }],
        },
        history: [{ fen: START_FEN, ply: 0, material: emptyMaterial }],
        board_eval: { cp: 20, terminal: false },
        material: emptyMaterial,
        human_color: 'white',
        status: 'active',
        game: {
            id: 'game-1',
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-01T00:00:00Z',
            human_color: 'white',
            level_key: 'beginner',
            status: 'active',
            active_branch_id: 'main',
        },
        branches: [],
        plans: [],
        chat: [],
        coaching_cards: [],
        undo_enabled: false,
        can_offer_draw: false,
        llm_api: 'ollama',
        default_model: 'llama3',
        model: 'llama3',
        models: ['llama3', 'mistral'],
        levels: [{ key: 'beginner', target_elo: 800 }],
        stockfish_path: '/usr/bin/stockfish',
        stockfish_found: true,
        coach_db_path: ':memory:',
        ...overrides,
    };
}