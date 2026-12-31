package engine

import "testing"

func TestLevelsCanonicalEloAndEveryPresetField(t *testing.T) {
	wantElo := map[string]int{
		"beginner":     800,
		"casual":       1100,
		"club":         1450,
		"intermediate": 1650,
		"advanced":     1900,
		"master":       2200,
		"max":          0,
	}

	names := LevelNames()
	if len(names) != len(wantElo) {
		t.Fatalf("LevelNames = %v, want %d presets", names, len(wantElo))
	}
	if got := Levels(); len(got) != len(wantElo) {
		t.Fatalf("Levels() = %d configs, want %d", len(got), len(wantElo))
	}

	for _, name := range names {
		elo, ok := TargetElo(name)
		if !ok {
			t.Fatalf("TargetElo(%s) missing", name)
		}
		if elo != wantElo[name] {
			t.Fatalf("TargetElo(%s) = %d, want %d", name, elo, wantElo[name])
		}

		cfg, err := PresetConfig(name)
		if err != nil {
			t.Fatalf("PresetConfig(%s): %v", name, err)
		}
		if cfg.Preset != name {
			t.Fatalf("%s Preset = %q", name, cfg.Preset)
		}
		if cfg.Elo != wantElo[name] {
			t.Fatalf("%s Elo = %d, want %d", name, cfg.Elo, wantElo[name])
		}

		switch name {
		case "beginner":
			assertSkill(t, name, cfg, 0)
			if cfg.Depth != 1 {
				t.Fatalf("beginner Depth = %d, want 1", cfg.Depth)
			}
			if cfg.MultiPV != 4 {
				t.Fatalf("beginner MultiPV = %d, want 4", cfg.MultiPV)
			}
			if !cfg.SoftPick {
				t.Fatal("beginner SoftPick must be true")
			}
			if cfg.TemperatureCP != 50 {
				t.Fatalf("beginner TemperatureCP = %d, want 50", cfg.TemperatureCP)
			}
			if cfg.UCILimitStrength || cfg.UCIElo != 0 || cfg.Nodes != 0 {
				t.Fatalf("beginner UCI/nodes = %+v", cfg)
			}
		case "casual":
			assertSkill(t, name, cfg, 3)
			if cfg.Depth != 5 {
				t.Fatalf("casual Depth = %d, want 5", cfg.Depth)
			}
			if cfg.SoftPick {
				t.Fatal("casual SoftPick must be false")
			}
			if cfg.MultiPV != 1 {
				t.Fatalf("casual MultiPV = %d, want 1 (no soft pick)", cfg.MultiPV)
			}
			if cfg.TemperatureCP != 0 {
				t.Fatalf("casual TemperatureCP = %d, want 0", cfg.TemperatureCP)
			}
			if cfg.UCILimitStrength || cfg.UCIElo != 0 || cfg.Nodes != 0 {
				t.Fatalf("casual UCI/nodes = %+v", cfg)
			}
		case "club", "intermediate", "advanced", "master":
			if cfg.SkillLevel != nil {
				t.Fatalf("%s SkillLevel = %v, want unset", name, *cfg.SkillLevel)
			}
			if !cfg.UCILimitStrength {
				t.Fatalf("%s UCILimitStrength must be true", name)
			}
			if cfg.UCIElo != wantElo[name] {
				t.Fatalf("%s UCIElo = %d, want %d", name, cfg.UCIElo, wantElo[name])
			}
			if cfg.SoftPick {
				t.Fatalf("%s SoftPick must be false", name)
			}
			if cfg.Depth != 0 || cfg.Nodes != 0 || cfg.MultiPV != 1 || cfg.TemperatureCP != 0 {
				t.Fatalf("%s extra fields = %+v", name, cfg)
			}
		case "max":
			assertSkill(t, name, cfg, 20)
			if cfg.Nodes != 250000 {
				t.Fatalf("max Nodes = %d, want 250000", cfg.Nodes)
			}
			if cfg.SoftPick || cfg.UCILimitStrength || cfg.UCIElo != 0 {
				t.Fatalf("max strength flags = %+v", cfg)
			}
			if cfg.Depth != 0 || cfg.MultiPV != 1 || cfg.TemperatureCP != 0 {
				t.Fatalf("max extra fields = %+v", cfg)
			}
		}
	}
}

func TestPresetConfigUnknownLevel(t *testing.T) {
	if _, err := PresetConfig("grandmaster"); err == nil {
		t.Fatal("unknown preset must error")
	}
	if _, ok := TargetElo("grandmaster"); ok {
		t.Fatal("unknown TargetElo must be missing")
	}
}

func TestBeginnerDefaultTemperatureWhenSoftPickUnset(t *testing.T) {
	cfg, err := PresetConfig("beginner")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SoftPick {
		t.Fatal("beginner SoftPick")
	}
	if cfg.TemperatureCP <= 0 {
		t.Fatal("SoftPick with TemperatureCP <= 0 must resolve to the beginner default 50")
	}
}

func assertSkill(t *testing.T, name string, cfg OpponentConfig, want int) {
	t.Helper()
	if cfg.SkillLevel == nil {
		t.Fatalf("%s SkillLevel unset, want %d", name, want)
	}
	if *cfg.SkillLevel != want {
		t.Fatalf("%s SkillLevel = %d, want %d", name, *cfg.SkillLevel, want)
	}
}
