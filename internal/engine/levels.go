package engine

import "fmt"

// DefaultSoftPickTemperatureCP is used when SoftPick is true and
// TemperatureCP is unset or non-positive, including the beginner preset.
const DefaultSoftPickTemperatureCP = 50

var levelOrder = []string{
	"beginner",
	"casual",
	"club",
	"intermediate",
	"advanced",
	"master",
	"max",
}

var targetElo = map[string]int{
	"beginner":     800,
	"casual":       1100,
	"club":         1450,
	"intermediate": 1650,
	"advanced":     1900,
	"master":       2200,
	"max":          0, // full strength
}

// LevelNames returns the named opponent presets in canonical order.
func LevelNames() []string {
	out := make([]string, len(levelOrder))
	copy(out, levelOrder)
	return out
}

// Levels returns every named preset resolved to its OpponentConfig, in
// canonical order.
func Levels() []OpponentConfig {
	out := make([]OpponentConfig, 0, len(levelOrder))
	for _, name := range levelOrder {
		cfg, err := PresetConfig(name)
		if err != nil {
			continue
		}
		out = append(out, cfg)
	}
	return out
}

// TargetElo returns the canonical target Elo for a named preset. max reports
// 0 to mean full strength.
func TargetElo(preset string) (int, bool) {
	elo, ok := targetElo[preset]
	return elo, ok
}

// PresetConfig resolves a named level to the OpponentConfig from design.md.
// Skill Level 0 is returned as a non-nil pointer so beginner strength is
// distinct from an unset skill option.
func PresetConfig(preset string) (OpponentConfig, error) {
	elo, ok := targetElo[preset]
	if !ok {
		return OpponentConfig{}, fmt.Errorf("unknown opponent level %q", preset)
	}

	cfg := OpponentConfig{
		Preset:  preset,
		Elo:     elo,
		MultiPV: 1,
	}

	switch preset {
	case "beginner":
		cfg.SkillLevel = intPtr(0)
		cfg.Depth = 1
		cfg.MultiPV = 4
		cfg.SoftPick = true
		cfg.TemperatureCP = DefaultSoftPickTemperatureCP
	case "casual":
		cfg.SkillLevel = intPtr(3)
		cfg.Depth = 5
	case "club", "intermediate", "advanced", "master":
		cfg.UCILimitStrength = true
		cfg.UCIElo = elo
	case "max":
		cfg.SkillLevel = intPtr(20)
		cfg.Nodes = 250000
	}

	if cfg.SoftPick && cfg.TemperatureCP <= 0 {
		cfg.TemperatureCP = DefaultSoftPickTemperatureCP
	}
	return cfg, nil
}

func intPtr(v int) *int {
	return &v
}
