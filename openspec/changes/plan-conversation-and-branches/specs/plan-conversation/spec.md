# Spec Delta: plan-conversation

## Purpose

Enables multi-turn Play-tab conversation beside the board grounded in the real position and checked plan, routing any user-suggested move or line through Stockfish first, refusing to guess on ambiguous wording, and resetting LLM context on board changes while keeping visible history.

## ADDED Requirements

### Requirement: Grounded side-by-side chat context
The Play tab MUST provide a side-by-side chat box (scrollable message history, text input, and send button) backed by `POST /api/plan/chat` that supplies the coach with the current real board position, the active checked plan (if any), its verified Stockfish/`python-chess` results, and the current position's prior chat turns. The LLM MUST NEVER make moves on the real board.

#### Scenario: Asking a follow-up about a checked plan
- **WHEN** the player submits a plan that breaks on `Ng4+` and asks in chat `"Wait, why couldn't I take back?"`
- **THEN** the backend answers using only the verified board and plan facts for that position and never mutates the live board

#### Scenario: Chat response verified with labeled fallback
- **WHEN** the LLM fails verification (after one retry) or no LLM server is reachable during chat
- **THEN** the backend returns a deterministic fact-based response marked with `fallback: true` and `fallback_reason`, logged on the server and labeled plainly in the chat UI

### Requirement: Socratic teaching without giving away the best move
By default, plan chat MUST coach the player's reasoning — helping them spot holes in their logic, missed defenders, or overlooked threats — and MUST NOT tell the player what move to play. Unless the player explicitly asks for the answer (or has already unlocked **Answer** for that plan/position), the backend MUST omit the better/best move from the chat LLM prompt and MUST reject any chat reply that leaks it.

#### Scenario: Discussing reasoning behind a flawed plan without spoiling
- **WHEN** the player acts out `c6, Qxc6, bxc6` in the `c6` test position and chats `"I played c6 to kick the queen and keep my pawns solid"` without asking for the answer
- **THEN** the backend omits `Qxe5` from the chat prompt, helps the player notice what they overlooked on the board, and rejects any LLM response that mentions `Qxe5`

#### Scenario: Player explicitly asks for the best move in chat
- **WHEN** the player explicitly asks in chat `"Okay, what should I play instead?"` (or clicks an explicit reveal-answer control)
- **THEN** the backend unlocks the verified best move in the chat prompt and explains why it works using the verified Stockfish facts

### Requirement: Stockfish verification of user-suggested moves or lines in chat
Whenever the player's chat message suggests a concrete new move or multi-ply line (in unambiguous SAN or UCI notation), the backend MUST parse and verify that move or line on a copy of the real board using `python-chess` and Stockfish (`check_plan()`) BEFORE invoking the LLM, passing the verified engine facts to the LLM.

#### Scenario: Player proposes an alternative move in chat
- **WHEN** the player types `"What about Qxe5 instead?"` in the `c6` test position
- **THEN** the backend deterministically parses `Qxe5` as a legal move, runs Stockfish on it first, and generates a reply grounded in that Stockfish evaluation

#### Scenario: Player proposes a multi-move line in chat
- **WHEN** the player types `"What if I play Qxf1+, Kh2, Rd8?"` in chat
- **THEN** the backend validates legality and evaluates the entire sequence through the Phase 2 plan checker before the coach comments on it

#### Scenario: Player proposes an illegal move in chat
- **WHEN** the player types a clearly parsed move that is illegal in the current position
- **THEN** the backend reports deterministically that the move is not legal in the current position (without letting the LLM hallucinate about it)

### Requirement: Ambiguity refusal without guessing
If the player's chat message refers to a move or piece ambiguously (for example, `"what if I move my knight?"` when multiple legal knight moves exist, or unclear prose describing an unidentifiable move), the backend MUST NOT guess which move was meant and MUST ask the player to play the line on the board using Plan mode.

#### Scenario: Ambiguous piece move in chat
- **WHEN** the player writes `"What if I push a pawn?"` or `"What if I move my knight to attack?"` where no single unambiguous legal move is specified
- **THEN** the coach does NOT guess a move and replies asking the player to play that idea on the board in Plan mode

#### Scenario: Disambiguation needed for two identical pieces
- **WHEN** two rooks can legally reach the same square and the player types `"Rd1"` without file/rank disambiguation
- **THEN** the backend detects the ambiguity via `python-chess`, refuses to guess, and asks the player to clarify or play it on the board

### Requirement: Position-change context clearing with preserved visible history
When the real board position changes (human plays a move, Stockfish replies, player clicks Undo, or starts a New Game), the backend and UI MUST clear the active LLM chat context sent on future turns while keeping earlier messages visible in the chat panel separated by a clear position-change divider.

#### Scenario: Making a real move resets chat context but preserves log
- **WHEN** the player chats about move 19, then plays a real move on the board and sends a new chat message at move 20
- **THEN** the chat UI still displays the move-19 messages above a divider, while the `/api/plan/chat` request for move 20 sends only the move-20 position context and does not include move-19 turns in the LLM prompt context

#### Scenario: Stale generation rejected in chat
- **WHEN** a chat request arrives with a `generation` or `fen` that no longer matches the live board
- **THEN** `/api/plan/chat` rejects it with HTTP 400 and the UI discards any stale in-flight chat reply
