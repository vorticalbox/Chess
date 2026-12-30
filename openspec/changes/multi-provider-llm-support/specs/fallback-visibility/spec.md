# Spec Delta: fallback-visibility

## Purpose

Ensures that whenever an LLM call fails or its output is rejected by deterministic verification, the server logs the reason clearly and the UI plainly identifies the shown text as a fallback rather than silently displaying canned prose.

## ADDED Requirements

### Requirement: Plain UI fallback indication across all coaching surfaces
Whenever any coaching, hint, PGN perspective, or FEN perspective response is produced by a deterministic fallback (due to model failure, timeout, empty/truncated output, or verification rejection), the response payload MUST include `fallback: true` and a concise `fallback_reason`, and the UI MUST visibly label the card as a fallback.

#### Scenario: Model server unreachable during Play coaching
- **WHEN** the LLM server is offline or returns an error while coaching a Play move
- **THEN** the backend returns the deterministic fallback with `fallback: true` and a non-empty `fallback_reason`, and the UI renders a plain fallback badge/banner on the coaching card

#### Scenario: Model output fails verification
- **WHEN** the LLM returns prose that fails `verify_strategic_output()` or tactical JSON verification in `coach_tactical()`
- **THEN** the backend returns the fallback response with `fallback: true` and `fallback_reason`, and the UI plainly marks the displayed text as a fallback

#### Scenario: Grounded LLM response succeeds
- **WHEN** the LLM returns a response that passes verification
- **THEN** `fallback` is `false` and the UI does not display the fallback warning indicator

### Requirement: Server-side logging of fallback causes
Whenever a model call fails or a model response is rejected and replaced by a fallback, the backend MUST emit a clear server log message recording the mode, model name, and exact failure or verification errors.

#### Scenario: Verification rejection logged
- **WHEN** `coach_strategic()` or `coach_tactical()` rejects a model reply and switches to fallback text
- **THEN** a warning log entry is emitted containing the mode, model identifier, and the list of verification errors or exception message
