package uci

import (
	"reflect"
	"testing"
)

func TestParseInfo(t *testing.T) {
	t.Parallel()

	cp := func(v int) *int { return &v }
	mate := func(v int) *int { return &v }

	tests := []struct {
		name    string
		line    string
		want    Info
		wantErr bool
	}{
		{
			name: "multipv 1 cp exact with pv",
			line: "info depth 12 seldepth 18 multipv 1 score cp 34 nodes 35000 nps 1000 time 20 pv e2e4 e7e5 g1f3",
			want: Info{
				Depth: 12, Nodes: 35000, MultiPV: 1,
				ScoreCP: cp(34), Bound: BoundExact,
				PV: []string{"e2e4", "e7e5", "g1f3"},
			},
		},
		{
			name: "multipv 2 lowerbound",
			line: "info depth 8 multipv 2 score cp -15 lowerbound nodes 1200 pv d2d4 d7d5",
			want: Info{
				Depth: 8, Nodes: 1200, MultiPV: 2,
				ScoreCP: cp(-15), Bound: BoundLower,
				PV: []string{"d2d4", "d7d5"},
			},
		},
		{
			name: "multipv 3 upperbound",
			line: "info depth 7 multipv 3 score cp 8 upperbound nodes 900 pv c2c4 e7e5",
			want: Info{
				Depth: 7, Nodes: 900, MultiPV: 3,
				ScoreCP: cp(8), Bound: BoundUpper,
				PV: []string{"c2c4", "e7e5"},
			},
		},
		{
			name: "mate score positive",
			line: "info depth 5 multipv 1 score mate 3 nodes 400 pv h5f7 e8f7",
			want: Info{
				Depth: 5, Nodes: 400, MultiPV: 1,
				ScoreMate: mate(3), Bound: BoundExact,
				PV: []string{"h5f7", "e8f7"},
			},
		},
		{
			name: "mate score negative with lowerbound",
			line: "info depth 4 score mate -2 lowerbound nodes 50 pv e8e7",
			want: Info{
				Depth: 4, Nodes: 50, MultiPV: 1,
				ScoreMate: mate(-2), Bound: BoundLower,
				PV: []string{"e8e7"},
			},
		},
		{
			name: "omitted multipv defaults to 1",
			line: "info depth 3 score cp 0 nodes 12 pv g1f3",
			want: Info{
				Depth: 3, Nodes: 12, MultiPV: 1,
				ScoreCP: cp(0), Bound: BoundExact,
				PV: []string{"g1f3"},
			},
		},
		{
			name: "info string is ignored",
			line: "info string NNUE evaluation using nn-xxxx.nnue",
			want: Info{MultiPV: 1, Bound: BoundExact},
		},
		{
			name: "currmove without score or pv",
			line: "info depth 10 currmove e2e4 currmovenumber 1",
			want: Info{Depth: 10, MultiPV: 1, Bound: BoundExact},
		},
		{
			name:    "not an info line",
			line:    "bestmove e2e4",
			wantErr: true,
		},
		{
			name:    "empty line",
			line:    "",
			wantErr: true,
		},
		{
			name:    "depth missing value",
			line:    "info depth",
			wantErr: true,
		},
		{
			name:    "depth non numeric",
			line:    "info depth xx nodes 10",
			wantErr: true,
		},
		{
			name:    "score missing kind",
			line:    "info depth 1 score",
			wantErr: true,
		},
		{
			name:    "score cp missing value",
			line:    "info depth 1 score cp",
			wantErr: true,
		},
		{
			name:    "score mate non numeric",
			line:    "info score mate zz pv e2e4",
			wantErr: true,
		},
		{
			name:    "score unknown kind",
			line:    "info score wdl 1 2 3",
			wantErr: true,
		},
		{
			name:    "pv missing moves",
			line:    "info depth 1 score cp 10 pv",
			wantErr: true,
		},
		{
			name:    "nodes missing value",
			line:    "info nodes",
			wantErr: true,
		},
		{
			name:    "multipv missing value",
			line:    "info multipv",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseInfo(tt.line)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseInfo(%q) err = nil, want error", tt.line)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseInfo(%q): %v", tt.line, err)
			}
			if !infoEqual(got, tt.want) {
				t.Fatalf("ParseInfo(%q)\n got %#v\nwant %#v", tt.line, got, tt.want)
			}
		})
	}
}

func TestParseBestMove(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		line    string
		want    BestMove
		wantErr bool
	}{
		{name: "plain", line: "bestmove e2e4", want: BestMove{Move: "e2e4"}},
		{name: "ponder", line: "bestmove e2e4 ponder e7e5", want: BestMove{Move: "e2e4", Ponder: "e7e5"}},
		{name: "none", line: "bestmove (none)", want: BestMove{Move: "(none)"}},
		{name: "promotion", line: "bestmove e7e8q", want: BestMove{Move: "e7e8q"}},
		{name: "missing move", line: "bestmove", wantErr: true},
		{name: "not bestmove", line: "info depth 1", wantErr: true},
		{name: "empty", line: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseBestMove(tt.line)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseBestMove(%q) err = nil, want error", tt.line)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseBestMove(%q): %v", tt.line, err)
			}
			if got != tt.want {
				t.Fatalf("ParseBestMove(%q) = %#v, want %#v", tt.line, got, tt.want)
			}
		})
	}
}

func TestParseUCIElo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		line    string
		wantMin int
		wantMax int
		wantOK  bool
	}{
		{
			name:    "stockfish uci elo",
			line:    "option name UCI_Elo type spin default 1320 min 1320 max 3190",
			wantMin: 1320, wantMax: 3190, wantOK: true,
		},
		{
			name:    "alternate range",
			line:    "option name UCI_Elo type spin default 1350 min 1350 max 2850",
			wantMin: 1350, wantMax: 2850, wantOK: true,
		},
		{
			name:   "other option",
			line:   "option name Skill Level type spin default 20 min 0 max 20",
			wantOK: false,
		},
		{
			name:   "missing min max",
			line:   "option name UCI_Elo type spin default 1320",
			wantOK: false,
		},
		{
			name:   "non numeric min",
			line:   "option name UCI_Elo type spin default 1320 min xx max 3190",
			wantOK: false,
		},
		{
			name:   "not an option line",
			line:   "id name Stockfish",
			wantOK: false,
		},
		{
			name:   "malformed option",
			line:   "option",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			min, max, ok := ParseUCIElo(tt.line)
			if ok != tt.wantOK || min != tt.wantMin || max != tt.wantMax {
				t.Fatalf("ParseUCIElo(%q) = (%d, %d, %v), want (%d, %d, %v)",
					tt.line, min, max, ok, tt.wantMin, tt.wantMax, tt.wantOK)
			}
		})
	}
}

func TestParseOptionSkillLevelName(t *testing.T) {
	t.Parallel()
	opt, err := ParseOption("option name Skill Level type spin default 20 min 0 max 20")
	if err != nil {
		t.Fatal(err)
	}
	if opt.Name != "Skill Level" || opt.Type != "spin" || opt.Min != "0" || opt.Max != "20" {
		t.Fatalf("ParseOption Skill Level = %#v", opt)
	}
}

func infoEqual(a, b Info) bool {
	if a.Depth != b.Depth || a.Nodes != b.Nodes || a.MultiPV != b.MultiPV || a.Bound != b.Bound {
		return false
	}
	if !intPtrEqual(a.ScoreCP, b.ScoreCP) || !intPtrEqual(a.ScoreMate, b.ScoreMate) {
		return false
	}
	return reflect.DeepEqual(a.PV, b.PV)
}

func intPtrEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
