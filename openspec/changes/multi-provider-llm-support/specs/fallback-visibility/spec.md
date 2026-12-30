# Spec Delta: fallback-visibility

## Purpose

Ensures that whenever an LLM call fails, returns an empty/truncated reply, or is rejected by deterministic verification, the server logs the exact reason clearly via structured logging (`log/slog`) and every coaching response carries an explicit fallback contract that the React UI renders plainly.

## ADDED Requirements

### Requirement: Standard fallback payload contract and plain UI indication
Whenever any coaching, plan-coaching, hint, chat, lesson, or review response is produced by a deterministic fallback (due to model failure, timeout, empty/truncated output, missing model, or verification rejection), the response payload MUST include `fallback: true` and a concise non-empty `fallback_reason`. Starting in Phase 4, the UI MUST visibly label the displayed card/message as a fallback. Phase 2 itself only defines the payload contract and server logging.

#### Scenario: Model server unreachable during coaching
- **WHEN** the LLM server is offline or returns an error while generating coaching text
- **THEN** the backend returns the deterministic template with `fallback: true` and a non-empty `fallback_reason`, and the UI renders a plain fallback badge/banner on the card

#### Scenario: Model output fails verification
- **WHEN** the LLM returns text that fails deterministic verification (after any permitted retry)
- **THEN** the backend returns the deterministic template with `fallback: true` and `fallback_reason`, and the UI plainly marks the displayed text as a fallback

#### Scenario: Grounded LLM response succeeds
- **WHEN** the LLM returns a response that passes verification
- **THEN** `fallback` is `false`, `fallback_reason` is `""`, and the UI does not display the fallback warning indicator

### Requirement: Server-side logging of empty, truncated, failed, and rejected replies
Whenever a model call fails, returns an empty string after thinking-block stripping, is truncated by the token limit (`DoneReason == "length"`), or is rejected by deterministic verification, the backend MUST emit a structured warning log entry (`log/slog`) recording the mode, model name, token count (when available), and exact failure or verification errors.

#### Scenario: Truncated or empty reply logged clearly
- **WHEN** a provider returns `DoneReason == "length"` or an empty stripped reply
- **THEN** a structured warning log entry is emitted containing the coaching mode, model identifier, token count, and truncation/empty reason

#### Scenario: Verification rejection logged
- **WHEN** deterministic verification rejects a model reply and switches to fallback text
- **THEN** a structured warning log entry is emitted containing the mode, model identifier, and the list of verification errors
