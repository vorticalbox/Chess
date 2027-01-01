package planchat

// ExtractKind classifies move-related content in user chat text.
type ExtractKind string

const (
	ExtractNone      ExtractKind = "none"
	ExtractLine      ExtractKind = "line"
	ExtractIllegal   ExtractKind = "illegal"
	ExtractAmbiguous ExtractKind = "ambiguous"
)

// ExtractResult is the outcome of ExtractChatMoves.
type ExtractResult struct {
	Kind     ExtractKind
	UCIMoves []string // line only, 1–8 plies
	Token    string   // illegal only — first offending token
}