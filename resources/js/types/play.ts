/** Server-provided centipawn or mate score (White POV). */
export type PackedScore = {
    cp?: number | null;
    mate?: number | null;
};

export type BoardEval = {
    cp?: number | null;
    mate?: number | null;
    terminal: boolean;
    outcome?: string;
    method?: string;
};

export type MaterialSnapshot = {
    white_captured: string[];
    black_captured: string[];
    white_material: number;
    black_material: number;
    white_delta: number;
    black_delta: number;
    /** Net material advantage from White's perspective (server-derived). */
    material_delta: number;
};

export type LegalMoveOption = {
    to: string;
    uci: string;
    promotion?: string;
};

/** Keyed by origin square (e.g. `e2`). */
export type LegalMovesMap = Record<string, LegalMoveOption[]>;

export type HumanColor = 'white' | 'black';

export type GameStatus = 'active' | 'completed';

export type HistoryFrameRole = 'prefix' | 'live';

export type HistoryFrame = {
    fen: string;
    san?: string;
    uci?: string;
    ply: number;
    from?: string;
    to?: string;
    role?: HistoryFrameRole;
    branch_id?: string;
    material: MaterialSnapshot;
};

export type GameSummary = {
    id: string;
    created_at: string;
    updated_at: string;
    human_color: HumanColor;
    level_key: string;
    target_elo?: number | null;
    status: GameStatus;
    result?: string | null;
    termination?: string | null;
    active_branch_id: string;
    pgn_snapshot?: string;
};

export type GameBranch = {
    game_id: string;
    id: string;
    parent_branch_id?: string | null;
    fork_ply: number;
    label: string;
    start_fen: string;
    root_moves_uci_json: string;
    history_json: string;
};

export type PlanBranch = {
    id: string;
    game_id: string;
    branch_id: string;
    ply_index: number;
    start_fen: string;
    moves_uci_json: string;
    moves_san_json: string;
    note: string;
    holds: number;
    break_ply?: number | null;
    result_json: string;
    created_at: string;
};

export type ChatMessage = {
    id: number;
    game_id: string;
    branch_id: string;
    ply_index: number;
    fen: string;
    role: string;
    content: string;
    ui_actions_json: string;
    fallback: boolean;
    fallback_reason: string;
    created_at: string;
};

export type CoachCardKind = 'move_grade' | 'coach' | 'divider';

export type CoachCard = {
    id?: string;
    kind?: CoachCardKind;
    ply_index: number;
    /** Move grade summary (when kind is move_grade). */
    grade_code?: string;
    loss_cp?: number;
    played_san?: string;
    played_uci?: string;
    /** Coach commentary (when kind is coach). */
    content?: string;
    fallback?: boolean;
    fallback_reason?: string;
    created_at?: string;
};

export type LevelOption = {
    key: string;
    label?: string;
    target_elo: number;
};

export type PreviewState = {
    fen: string;
    last_move?: { from: string; to: string } | null;
    check_square?: string | null;
    label?: string;
};

export type ReplayFrame = {
    uci: string;
    san: string;
    from: string;
    to: string;
    fen: string;
    check_square: string;
};

export type PlanLegalResponse = {
    fen: string;
    turn: 'white' | 'black';
    last_move?: { from: string; to: string; uci: string; san: string } | null;
    check_square: string;
    legal_moves: LegalMovesMap;
    ply_count: number;
    san_list: string[];
    is_game_over: boolean;
    termination: string;
    material: MaterialSnapshot;
};

export type PlanPlyResult = {
    ply_index: number;
    uci: string;
    san: string;
    side: 'player' | 'opponent';
    grade_code?: string;
    grade_label?: string;
    loss_cp?: number;
    opp_class?: string;
    refutation_uci?: string;
    refutation_san?: string;
    refutation_line_san: string[];
    refutation_frames: ReplayFrame[];
    net_material_change?: number;
    punishing_facts?: Record<string, unknown>;
    best_reply_uci?: string;
    best_reply_san?: string;
    best_reply_line_san: string[];
    best_reply_frames: ReplayFrame[];
    plan_vs_best?: string;
};

export type PlanCoachLevel = 'nudge' | 'pointer' | 'answer';

export type CoachArrowRole = 'threat' | 'idea';

export type CoachHighlightRole = 'threat' | 'focus' | 'vulnerable';

export type HighlightSquaresAction = {
    type: 'highlight_squares';
    squares: string[];
    role?: CoachHighlightRole;
};

export type CoachArrow = {
    from: string;
    to: string;
    role?: CoachArrowRole;
};

export type DrawArrowsAction = {
    type: 'draw_arrows';
    arrows: CoachArrow[];
};

export type ShowLineAction = {
    type: 'show_line';
    moves: string[];
    label?: string;
    frames: ReplayFrame[];
};

export type OpenForkAction = {
    type: 'open_fork';
    label: string;
    seed_moves?: string[];
    seed_uci?: string[];
};

/** Position context for a coach message that offers open_fork. */
export type CoachOpenForkOrigin = {
    branch_id: string;
    ply_index: number;
    fen: string;
};

export type CoachOpenForkRequest = OpenForkAction & CoachOpenForkOrigin;

export type UiAction =
    | HighlightSquaresAction
    | DrawArrowsAction
    | ShowLineAction
    | OpenForkAction;

export type PlanCoachResponse = {
    plan_id: string;
    level: PlanCoachLevel;
    content: string;
    fallback: boolean;
    fallback_reason: string;
    attempts: number;
    allow_answer: boolean;
    ui_actions?: UiAction[];
};

export type HintResponse = {
    level: number;
    reveal_answer: boolean;
    content: string;
    fallback: boolean;
    fallback_reason: string;
    attempts: number;
    allow_answer: boolean;
    max_level?: number;
    best_san?: string;
    best_uci?: string;
    ui_actions?: UiAction[];
};

export type PlanCoachUIAction = {
    kind: 'plan_coach';
    level: PlanCoachLevel;
    plan_id: string;
};

export type SocraticHintUIAction = {
    kind: 'socratic_hint';
    level: number;
    reveal: boolean;
};

export type PlanChatUIAction = {
    kind: 'plan_chat';
};

export type PlanChatResponse = {
    content: string;
    fallback: boolean;
    fallback_reason: string;
    attempts: number;
    allow_answer: boolean;
    ui_actions?: UiAction[];
};

export type CoachChatEntry = {
    kind: 'user' | 'coach' | 'divider';
    id: number;
    content: string;
    fallback: boolean;
    fallback_reason: string;
    branch_id: string;
    ply_index: number;
    fen: string;
    visual_actions?: UiAction[];
};

export type CoachRailPlanCoachEntry = {
    source: 'chat' | 'live';
    id: number | string;
    plan_id: string;
    level: PlanCoachLevel;
    content: string;
    fallback: boolean;
    fallback_reason: string;
    branch_id: string;
    ply_index: number;
    fen: string;
    visual_actions?: UiAction[];
    created_at?: string;
};

export type CoachRailHintEntry = {
    source: 'chat' | 'live';
    id: number | string;
    level: number;
    reveal: boolean;
    content: string;
    fallback: boolean;
    fallback_reason: string;
    branch_id: string;
    ply_index: number;
    fen: string;
    best_san?: string;
    best_uci?: string;
    visual_actions?: UiAction[];
    created_at?: string;
};

export type PlanCheckResponse = {
    plan_id: string;
    anchor_ply: number;
    start_fen: string;
    human_color: HumanColor;
    note: string;
    holds: boolean;
    break_ply: number | null;
    break_kind: string | null;
    opponent_had_better: boolean;
    summary: string;
    plies: PlanPlyResult[];
    move_verdicts: string[];
    show_me: {
        plan_frames: ReplayFrame[];
        refutation_frames: ReplayFrame[];
    };
};

export type PlayStatus = {
    fen: string;
    generation: number;
    allow_answer?: boolean;
    /** When present, true iff the human may open Plan mode on the live board. */
    can_plan?: boolean;
    can_hint?: boolean;
    legal_moves: LegalMovesMap;
    history: HistoryFrame[];
    fork_ply?: number;
    mainline_prefix?: HistoryFrame[];
    sandbox_finished?: boolean;
    sandbox_result?: string | null;
    sandbox_termination?: string | null;
    board_eval: BoardEval;
    material: MaterialSnapshot;
    human_color: HumanColor;
    status: GameStatus;
    result?: string | null;
    termination?: string | null;
    game: GameSummary;
    branches: GameBranch[];
    plans: PlanBranch[];
    chat: ChatMessage[];
    coaching_cards: CoachCard[];
    undo_enabled: boolean;
    can_offer_draw: boolean;
    last_move?: { from: string; to: string } | null;
    check_square?: string | null;
    llm_api: string;
    default_model: string;
    model: string;
    models: string[];
    levels: LevelOption[];
    stockfish_path: string;
    stockfish_found: boolean;
    coach_db_path: string;
};

export type MoveGradeResult = {
    code: string;
    label: string;
    loss_cp: number;
    ply?: number;
};

export type MoveResponse = {
    grade: MoveGradeResult;
    status: PlayStatus;
};

export type DrawResponse = {
    accepted: boolean;
    status: PlayStatus;
};

export type ProfileCounts = {
    completed_games: number;
    active_games: number;
    move_grade: number;
    plan_check: number;
    game_summary: number;
};

export type LearnerProfile = {
    id: number;
    estimated_elo: number;
    rating_rd: number;
    adaptive_enabled: boolean;
    target_level_json?: string | null;
    onboarding_completed: boolean;
    focus_summary_json?: string | null;
    updated_at: string;
};

export type ProfileResponse = LearnerProfile &
    ProfileCounts & {
        stockfish_path?: string;
        stockfish_found?: boolean;
        coach_db_path?: string;
        llm_api?: string;
        model?: string;
    };

export type SavedGameListItem = {
    id: string;
    created_at: string;
    updated_at: string;
    human_color: HumanColor;
    level_key: string;
    status: GameStatus;
    result?: string | null;
    move_count?: number;
};

export type GamesListResponse = {
    games: SavedGameListItem[];
};