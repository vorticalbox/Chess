// Package coachstore persists local chess-teaching state in a dedicated SQLite
// database, separate from Laravel's DATABASE_URL store (sessions, cache, jobs).
//
// There are no accounts, login, or users table. A single learner_profile row
// (id=1) holds skill, onboarding, and focus state for the local player.
//
// CoachStore is the repository contract later phases use for games, playable
// move-tree branches, saved plans, chat, coaching metrics, lesson progress,
// and the learner profile. Chess rules stay in Go and Stockfish; this package
// stores FENs, UCI/SAN JSON, and PGN snapshots as opaque strings.
//
// Schema timestamps are TEXT columns holding RFC3339 UTC strings. Callers
// format writes with FormatTimestamp / NowTimestamp and must not mix
// schema.Timestamp or time.Time model fields with those TEXT columns.
package coachstore
