package coachstore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
)

func testContext() context.Context {
	return context.Background()
}

func openMemoryStore(t *testing.T) *Store {
	t.Helper()
	assertIsolatedCoachPath(t, MemoryPath)
	return openStore(t, Options{Path: MemoryPath})
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, _ := openTestStoreWithPath(t)
	return store
}

func openTestStoreWithPath(t *testing.T) (*Store, string) {
	t.Helper()
	path := isolatedTempDBPath(t)
	return openStore(t, Options{Path: path}), path
}

func isolatedTempDBPath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "coach.db")
	assertIsolatedCoachPath(t, path)
	return path
}

func openStore(t *testing.T, opts Options) *Store {
	t.Helper()
	assertIsolatedCoachPath(t, ResolvePath(opts.Path, opts.BasePath))

	store, err := Open(opts)
	if err != nil {
		t.Fatalf("Open(%+v): %v", opts, err)
	}
	t.Cleanup(func() {
		if err := store.Close(testContext()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return store
}

func reopenStore(t *testing.T, path string) *Store {
	t.Helper()
	assertIsolatedCoachPath(t, path)
	store, err := Open(Options{Path: path})
	if err != nil {
		t.Fatalf("reopen %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := store.Close(testContext()); err != nil {
			t.Errorf("Close reopened store: %v", err)
		}
	})
	return store
}

func assertIsolatedCoachPath(t *testing.T, path string) {
	t.Helper()
	if path == MemoryPath {
		return
	}

	resolved := path
	if !filepath.IsAbs(resolved) {
		abs, err := filepath.Abs(resolved)
		if err != nil {
			t.Fatalf("resolve test db path %q: %v", path, err)
		}
		resolved = abs
	}
	resolved = filepath.Clean(resolved)

	root := moduleRoot(t)
	realCoachDB := filepath.Clean(filepath.Join(root, DefaultDBPath))
	realCoachDir := filepath.Clean(filepath.Join(root, ".chess-coach"))
	realAppDB := filepath.Clean(filepath.Join(root, "storage", "database.sqlite"))

	if resolved == realCoachDB || resolved == realAppDB {
		t.Fatalf("test helper resolved real database path %s", resolved)
	}
	if isPathInside(resolved, realCoachDir) {
		t.Fatalf("test helper resolved path %s under real coach dir %s", resolved, realCoachDir)
	}
	if strings.HasSuffix(resolved, string(filepath.Separator)+filepath.Join("storage", "database.sqlite")) {
		t.Fatalf("test helper resolved Laravel database path %s", resolved)
	}
}

func isPathInside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found while locating module root")
		}
		dir = parent
	}
}

func ptr[T any](v T) *T {
	return &v
}

func mustCreateGame(t *testing.T, store *Store, game *Game, startFEN string) {
	t.Helper()
	if err := store.CreateGame(testContext(), game, startFEN); err != nil {
		t.Fatalf("CreateGame(%s): %v", game.ID, err)
	}
}

func mustLoadGame(t *testing.T, store *Store, gameID string) *LoadedGame {
	t.Helper()
	loaded, err := store.LoadGame(testContext(), gameID)
	if err != nil {
		t.Fatalf("LoadGame(%s): %v", gameID, err)
	}
	return loaded
}

func mustGetProfile(t *testing.T, store *Store) *LearnerProfile {
	t.Helper()
	profile, err := store.GetLearnerProfile(testContext())
	if err != nil {
		t.Fatalf("GetLearnerProfile: %v", err)
	}
	return profile
}

func countRows[T any](t *testing.T, store *Store) int {
	t.Helper()
	n, err := db.Table(tableName[T]()).Count(store.Context(testContext()))
	if err != nil {
		t.Fatalf("count %s: %v", tableName[T](), err)
	}
	return n
}

func tableName[T any]() string {
	var zero T
	switch any(zero).(type) {
	case LearnerProfile:
		return "learner_profile"
	case Game:
		return "games"
	case GameBranch:
		return "game_branches"
	case PlanBranch:
		return "plan_branches"
	case ChatMessage:
		return "chat_messages"
	case CoachingMetric:
		return "coaching_metrics"
	case LessonProgress:
		return "lesson_progress"
	default:
		panic("unknown coachstore model")
	}
}

func assertGameEqual(t *testing.T, got, want Game) {
	t.Helper()
	if got.ID != want.ID ||
		got.CreatedAt != want.CreatedAt ||
		got.UpdatedAt != want.UpdatedAt ||
		got.HumanColor != want.HumanColor ||
		got.LevelKey != want.LevelKey ||
		got.Status != want.Status ||
		got.ActiveBranchID != want.ActiveBranchID ||
		got.PGNSnapshot != want.PGNSnapshot {
		t.Fatalf("game mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	assertInt64Ptr(t, "target_elo", got.TargetElo, want.TargetElo)
	assertStringPtr(t, "result", got.Result, want.Result)
	assertStringPtr(t, "termination", got.Termination, want.Termination)
}

func assertBranchEqual(t *testing.T, got, want GameBranch) {
	t.Helper()
	if got.GameID != want.GameID ||
		got.ID != want.ID ||
		got.ForkPly != want.ForkPly ||
		got.Label != want.Label ||
		got.StartFEN != want.StartFEN ||
		got.RootMovesUCIJSON != want.RootMovesUCIJSON ||
		got.HistoryJSON != want.HistoryJSON {
		t.Fatalf("branch mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	assertStringPtr(t, "parent_branch_id", got.ParentBranchID, want.ParentBranchID)
}

func assertPlanEqual(t *testing.T, got, want PlanBranch) {
	t.Helper()
	if got.ID != want.ID ||
		got.GameID != want.GameID ||
		got.BranchID != want.BranchID ||
		got.PlyIndex != want.PlyIndex ||
		got.StartFEN != want.StartFEN ||
		got.MovesUCIJSON != want.MovesUCIJSON ||
		got.MovesSANJSON != want.MovesSANJSON ||
		got.Note != want.Note ||
		got.Holds != want.Holds ||
		got.ResultJSON != want.ResultJSON ||
		got.CreatedAt != want.CreatedAt {
		t.Fatalf("plan mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	assertInt64Ptr(t, "break_ply", got.BreakPly, want.BreakPly)
}

func assertChatEqual(t *testing.T, got, want ChatMessage) {
	t.Helper()
	if got.ID != want.ID ||
		got.GameID != want.GameID ||
		got.BranchID != want.BranchID ||
		got.PlyIndex != want.PlyIndex ||
		got.FEN != want.FEN ||
		got.Role != want.Role ||
		got.Content != want.Content ||
		got.UIActionsJSON != want.UIActionsJSON ||
		got.Fallback != want.Fallback ||
		got.FallbackReason != want.FallbackReason ||
		got.CreatedAt != want.CreatedAt {
		t.Fatalf("chat mismatch:\n got=%+v\nwant=%+v", got, want)
	}
}

func assertMetricEqual(t *testing.T, got, want CoachingMetric) {
	t.Helper()
	if got.ID != want.ID ||
		got.GameID != want.GameID ||
		got.CreatedAt != want.CreatedAt ||
		got.Kind != want.Kind ||
		got.DetailJSON != want.DetailJSON {
		t.Fatalf("metric mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	assertInt64Ptr(t, "ply", got.Ply, want.Ply)
	assertInt64Ptr(t, "loss_cp", got.LossCP, want.LossCP)
	assertStringPtr(t, "grade_code", got.GradeCode, want.GradeCode)
	assertStringPtr(t, "motif", got.Motif, want.Motif)
}

func assertLessonEqual(t *testing.T, got, want LessonProgress) {
	t.Helper()
	if got.ID != want.ID ||
		got.Status != want.Status ||
		got.Attempts != want.Attempts ||
		got.DetailJSON != want.DetailJSON {
		t.Fatalf("lesson mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	assertStringPtr(t, "completed_at", got.CompletedAt, want.CompletedAt)
}

func assertProfileFields(t *testing.T, got *LearnerProfile, elo int64, rd float64, adaptive, onboarding int64, target, focus *string) {
	t.Helper()
	if got.ID != 1 {
		t.Fatalf("profile id = %d, want 1", got.ID)
	}
	if got.EstimatedElo != elo {
		t.Fatalf("estimated_elo = %d, want %d", got.EstimatedElo, elo)
	}
	if got.RatingRd != rd {
		t.Fatalf("rating_rd = %v, want %v", got.RatingRd, rd)
	}
	if got.AdaptiveEnabled != adaptive {
		t.Fatalf("adaptive_enabled = %d, want %d", got.AdaptiveEnabled, adaptive)
	}
	if got.OnboardingCompleted != onboarding {
		t.Fatalf("onboarding_completed = %d, want %d", got.OnboardingCompleted, onboarding)
	}
	assertStringPtr(t, "target_level_json", got.TargetLevelJSON, target)
	assertStringPtr(t, "focus_summary_json", got.FocusSummaryJSON, focus)
}

func assertLoadedGameEqual(t *testing.T, got, want *LoadedGame) {
	t.Helper()
	assertGameEqual(t, got.Game, want.Game)
	if len(got.Branches) != len(want.Branches) {
		t.Fatalf("branches len = %d, want %d", len(got.Branches), len(want.Branches))
	}
	for i := range want.Branches {
		assertBranchEqual(t, got.Branches[i], want.Branches[i])
	}
	if len(got.Plans) != len(want.Plans) {
		t.Fatalf("plans len = %d, want %d", len(got.Plans), len(want.Plans))
	}
	for i := range want.Plans {
		assertPlanEqual(t, got.Plans[i], want.Plans[i])
	}
	if len(got.Chat) != len(want.Chat) {
		t.Fatalf("chat len = %d, want %d", len(got.Chat), len(want.Chat))
	}
	for i := range want.Chat {
		assertChatEqual(t, got.Chat[i], want.Chat[i])
	}
}

func assertStringPtr(t *testing.T, field string, got, want *string) {
	t.Helper()
	switch {
	case got == nil && want == nil:
		return
	case got == nil || want == nil:
		t.Fatalf("%s pointer mismatch: got=%v want=%v", field, got, want)
	case *got != *want:
		t.Fatalf("%s = %q, want %q", field, *got, *want)
	}
}

func assertInt64Ptr(t *testing.T, field string, got, want *int64) {
	t.Helper()
	switch {
	case got == nil && want == nil:
		return
	case got == nil || want == nil:
		t.Fatalf("%s pointer mismatch: got=%v want=%v", field, got, want)
	case *got != *want:
		t.Fatalf("%s = %d, want %d", field, *got, *want)
	}
}

func findBranch(t *testing.T, branches []GameBranch, id string) GameBranch {
	t.Helper()
	for _, branch := range branches {
		if branch.ID == id {
			return branch
		}
	}
	t.Fatalf("branch %q not found in %+v", id, branches)
	return GameBranch{}
}
