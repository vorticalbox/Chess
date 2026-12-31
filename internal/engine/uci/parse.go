package uci

import (
	"fmt"
	"strconv"
	"strings"
)

// Bound values reported on parsed info scores. They match the engine
// package BoundExact / BoundLower / BoundUpper strings.
const (
	BoundExact = "exact"
	BoundLower = "lower"
	BoundUpper = "upper"
)

// Info is one parsed UCI "info" line. ScoreCP and ScoreMate are mutually
// exclusive when a score is present. MultiPV defaults to 1 when omitted.
type Info struct {
	Depth     int
	Nodes     int
	MultiPV   int
	ScoreCP   *int
	ScoreMate *int
	Bound     string
	PV        []string
}

// BestMove is a parsed UCI "bestmove" line. Ponder is empty when the
// engine omits a ponder move. Move is "(none)" on terminal positions.
type BestMove struct {
	Move   string
	Ponder string
}

// Option is a parsed UCI "option" line. Min and Max are set for spin
// options that advertise a range.
type Option struct {
	Name    string
	Type    string
	Default string
	Min     string
	Max     string
}

var infoKeywords = map[string]struct{}{
	"depth": {}, "seldepth": {}, "multipv": {}, "score": {}, "cp": {},
	"mate": {}, "lowerbound": {}, "upperbound": {}, "nodes": {}, "nps": {},
	"hashfull": {}, "tbhits": {}, "time": {}, "pv": {}, "currmove": {},
	"currmovenumber": {}, "string": {}, "refutation": {}, "currline": {},
	"wdl": {}, "cpuload": {},
}

// ParseInfo parses a UCI info line, extracting depth, nodes, MultiPV,
// score cp|mate, lowerbound|upperbound, and pv. Unknown tokens are
// ignored. "info string ..." is accepted and returns an empty Info.
func ParseInfo(line string) (Info, error) {
	info := Info{MultiPV: 1, Bound: BoundExact}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) == 0 || fields[0] != "info" {
		return Info{}, fmt.Errorf("uci: not an info line: %q", line)
	}
	if len(fields) >= 2 && fields[1] == "string" {
		return info, nil
	}

	for i := 1; i < len(fields); i++ {
		switch fields[i] {
		case "depth":
			v, err := takeInt(fields, &i, "depth")
			if err != nil {
				return Info{}, err
			}
			info.Depth = v
		case "nodes":
			v, err := takeInt(fields, &i, "nodes")
			if err != nil {
				return Info{}, err
			}
			info.Nodes = v
		case "multipv":
			v, err := takeInt(fields, &i, "multipv")
			if err != nil {
				return Info{}, err
			}
			if v > 0 {
				info.MultiPV = v
			}
		case "score":
			if err := parseScore(fields, &i, &info); err != nil {
				return Info{}, err
			}
		case "lowerbound":
			info.Bound = BoundLower
		case "upperbound":
			info.Bound = BoundUpper
		case "pv":
			if i+1 >= len(fields) {
				return Info{}, fmt.Errorf("uci: info pv missing moves: %q", line)
			}
			info.PV = append([]string{}, fields[i+1:]...)
			return info, nil
		case "string":
			return info, nil
		case "wdl":
			if i+3 >= len(fields) {
				return Info{}, fmt.Errorf("uci: truncated wdl score: %q", line)
			}
			i += 3
		case "seldepth", "nps", "hashfull", "tbhits", "time", "currmove",
			"currmovenumber", "cpuload":
			if _, err := takeToken(fields, &i, fields[i]); err != nil {
				return Info{}, err
			}
		default:
			// Unknown keyword: skip a following value when it is not itself a keyword.
			if i+1 < len(fields) && !isInfoKeyword(fields[i+1]) {
				i++
			}
		}
	}
	return info, nil
}

func parseScore(fields []string, i *int, info *Info) error {
	kind, err := takeToken(fields, i, "score")
	if err != nil {
		return err
	}
	switch kind {
	case "cp":
		v, err := takeInt(fields, i, "score cp")
		if err != nil {
			return err
		}
		info.ScoreCP = intPtr(v)
		info.ScoreMate = nil
	case "mate":
		v, err := takeInt(fields, i, "score mate")
		if err != nil {
			return err
		}
		info.ScoreMate = intPtr(v)
		info.ScoreCP = nil
	default:
		return fmt.Errorf("uci: invalid score kind %q", kind)
	}
	return nil
}

// ParseBestMove parses a UCI bestmove line, including an optional ponder move.
func ParseBestMove(line string) (BestMove, error) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 || fields[0] != "bestmove" {
		return BestMove{}, fmt.Errorf("uci: not a bestmove line: %q", line)
	}
	bm := BestMove{Move: fields[1]}
	if len(fields) >= 4 && fields[2] == "ponder" {
		bm.Ponder = fields[3]
	}
	return bm, nil
}

// ParseOption parses a UCI option line. Option names may contain spaces
// (for example "Skill Level"); the name is every token between "name"
// and "type".
func ParseOption(line string) (Option, error) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 || fields[0] != "option" {
		return Option{}, fmt.Errorf("uci: not an option line: %q", line)
	}

	var opt Option
	i := 1
	for i < len(fields) {
		key := fields[i]
		i++
		switch key {
		case "name":
			start := i
			for i < len(fields) && fields[i] != "type" {
				i++
			}
			if start == i {
				return Option{}, fmt.Errorf("uci: option missing name: %q", line)
			}
			opt.Name = strings.Join(fields[start:i], " ")
		case "type":
			if i >= len(fields) {
				return Option{}, fmt.Errorf("uci: option missing type: %q", line)
			}
			opt.Type = fields[i]
			i++
		case "default":
			start := i
			for i < len(fields) && fields[i] != "min" && fields[i] != "max" && fields[i] != "var" {
				i++
			}
			opt.Default = strings.Join(fields[start:i], " ")
		case "min":
			if i >= len(fields) {
				return Option{}, fmt.Errorf("uci: option missing min: %q", line)
			}
			opt.Min = fields[i]
			i++
		case "max":
			if i >= len(fields) {
				return Option{}, fmt.Errorf("uci: option missing max: %q", line)
			}
			opt.Max = fields[i]
			i++
		case "var":
			if i < len(fields) {
				i++
			}
		default:
			return Option{}, fmt.Errorf("uci: unexpected option token %q in %q", key, line)
		}
	}
	if opt.Name == "" {
		return Option{}, fmt.Errorf("uci: option missing name: %q", line)
	}
	return opt, nil
}

// ParseUCIElo extracts min/max from an "option name UCI_Elo ..." line.
// ok is false when the line is not a UCI_Elo option or min/max are missing
// or non-numeric.
func ParseUCIElo(line string) (min, max int, ok bool) {
	opt, err := ParseOption(line)
	if err != nil || opt.Name != "UCI_Elo" {
		return 0, 0, false
	}
	min, errMin := strconv.Atoi(opt.Min)
	max, errMax := strconv.Atoi(opt.Max)
	if errMin != nil || errMax != nil {
		return 0, 0, false
	}
	return min, max, true
}

// ParseIDName returns the engine name from an "id name ..." line.
func ParseIDName(line string) (string, bool) {
	line = strings.TrimSpace(line)
	const prefix = "id name "
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	if name == "" {
		return "", false
	}
	return name, true
}

func takeToken(fields []string, i *int, field string) (string, error) {
	if *i+1 >= len(fields) {
		return "", fmt.Errorf("uci: info %s missing value", field)
	}
	*i++
	return fields[*i], nil
}

func takeInt(fields []string, i *int, field string) (int, error) {
	tok, err := takeToken(fields, i, field)
	if err != nil {
		return 0, err
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("uci: invalid info %s %q: %w", field, tok, err)
	}
	return v, nil
}

func isInfoKeyword(tok string) bool {
	_, ok := infoKeywords[tok]
	return ok
}

func intPtr(v int) *int {
	return &v
}
