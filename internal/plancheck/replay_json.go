package plancheck

import "github.com/vorticalbox/chess/internal/engine"

// FramesToJSON converts engine replay frames to JSON DTOs with non-nil slices.
func FramesToJSON(frames []engine.ReplayFrame) []ReplayFrameJSON {
	if len(frames) == 0 {
		return []ReplayFrameJSON{}
	}
	out := make([]ReplayFrameJSON, len(frames))
	for i, f := range frames {
		out[i] = ReplayFrameJSON{
			UCI:         f.UCI,
			SAN:         f.SAN,
			From:        f.From,
			To:          f.To,
			FEN:         f.FEN,
			CheckSquare: f.CheckSquare,
		}
	}
	return out
}
