package feature_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/services"
)

func TestPlayMoveGradesAndReplies(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	if res.Grade.Code == "" || res.Grade.Ply != 1 {
		t.Fatalf("grade: %+v", res.Grade)
	}
	if len(res.Status.History) < 2 {
		t.Fatalf("history len %d, want >=2 after opponent reply", len(res.Status.History))
	}
	assertPlaySnapshotFields(t, res.Status)
}

func TestNewGameBlackEngineOpens(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	st = client.PostJSON("/api/new_game", map[string]any{
		"generation": st.Generation,
		"color":      "black",
		"level":      "beginner",
	}).AssertOK().JSON[coachsession.Status]()
	if st.HumanColor != "black" || len(st.History) < 1 {
		t.Fatalf("unexpected new game status: %+v", st)
	}
	if st.UndoEnabled {
		t.Fatal("undo should stay disabled until the human moves")
	}
}

func TestFoolsMateCompletesAndBlocksFurtherMoves(t *testing.T) {
	client := newPlayClient(t)
	swapScriptedOpponent(t, client, "e7e5", "d8h4")
	st := getStatus(t, client)
	for _, uci := range []string{"f2f3", "g2g4"} {
		res := postMove(t, client, st.Generation, uci)
		st = res.Status
	}
	assertCompletedTermination(t, st, "checkmate")
	assertHTTPConflictCompleted(t, client, st.Generation)
}

func TestStalemateCompletesOnMove(t *testing.T) {
	client := newPlayClient(t)
	seedMainlineHistory(t, client, "7k/6K1/6Q1/8/8/8/8/8 w - - 0 1", nil)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "g7f8")
	assertCompletedTermination(t, res.Status, "stalemate")
	assertHTTPConflictCompleted(t, client, res.Status.Generation)
}

func TestFiftyMoveCompletesOnMove(t *testing.T) {
	client := newPlayClient(t)
	seedMainlineHistory(t, client, "8/8/8/4k3/8/8/4K3/7R w - - 99 100", nil)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2f2")
	assertCompletedTermination(t, res.Status, "fifty_move")
}

func TestInsufficientMaterialCompletesOnMove(t *testing.T) {
	client := newPlayClient(t)
	seedMainlineHistory(t, client, "4k3/8/8/3p4/4K3/8/8/8 w - - 0 1", nil)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e4d5")
	assertCompletedTermination(t, res.Status, "insufficient_material")
}

func TestThreefoldCompletesOnMove(t *testing.T) {
	client := newPlayClient(t)
	seed := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6"}
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, seed)
	swapScriptedOpponent(t, client, "f6g8")
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "f3g1")
	assertCompletedTermination(t, res.Status, "threefold")
	assertHTTPConflictCompleted(t, client, res.Status.Generation)
}

func TestPawnPromotionUCI(t *testing.T) {
	client := newPlayClient(t)
	seedMainlineHistory(t, client, "7k/4P3/8/8/8/8/8/2K5 w - - 0 1", nil)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e7e8q")
	if res.Status.Status != coachstore.GameStatusActive && res.Status.Status != coachstore.GameStatusCompleted {
		t.Fatalf("status = %q after promotion", res.Status.Status)
	}
	if len(res.Status.History) < 2 {
		t.Fatal("expected history after promotion")
	}
	found := false
	for _, frame := range res.Status.History {
		if frame.UCI == "e7e8q" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("history missing e7e8q promotion, last frames: %+v", res.Status.History[len(res.Status.History)-2:])
	}
}

func TestMoveCoachFallbackWithoutLLM(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	card := client.PostJSON("/api/move/coach", map[string]any{
		"generation": res.Status.Generation,
		"ply":        res.Grade.Ply,
	}).AssertOK().JSON[coachsession.CoachCard]()
	if !card.Fallback || card.FallbackReason == "" || card.Content == "" {
		t.Fatalf("expected fallback card: %+v", card)
	}
}

func TestMoveCoachEmptyAfterStripThinking(t *testing.T) {
	client := newPlayClient(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{Content: "<think>hmm</think>"}, nil
	}
	swapCoachLLM(t, client, llm)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	card := client.PostJSON("/api/move/coach", map[string]any{
		"generation": res.Status.Generation,
		"ply":        res.Grade.Ply,
	}).AssertOK().JSON[coachsession.CoachCard]()
	if !card.Fallback || card.FallbackReason != "empty_after_strip" || card.Content == "" {
		t.Fatalf("card: %+v", card)
	}
}

func TestResignCompletesGame(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	st = client.PostJSON("/api/resign", map[string]any{"generation": st.Generation}).AssertOK().JSON[coachsession.Status]()
	if st.Status != coachstore.GameStatusCompleted {
		t.Fatal("expected completed after resign")
	}
	if st.Result == nil || *st.Result != "0-1" {
		t.Fatalf("result = %v, want 0-1 for white resign", st.Result)
	}
}

func TestUndoTrimsChatAndMetrics(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	client.PostJSON("/api/move/coach", map[string]any{
		"generation": res.Status.Generation,
		"ply":        res.Grade.Ply,
	}).AssertOK()
	st = client.PostJSON("/api/undo", map[string]any{"generation": res.Status.Generation}).AssertOK().JSON[coachsession.Status]()
	if len(st.CoachingCards) != 0 {
		t.Fatalf("expected trimmed cards, got %+v", st.CoachingCards)
	}
	svc := services.From(client.Context())
	msgs, err := svc.Store.ListChatMessages(context.Background(), st.Game.ID)
	if err != nil {
		t.Fatalf("list chat: %v", err)
	}
	for _, msg := range msgs {
		if msg.Role == "divider" && msg.Content == "Position changed — new chat context" {
			continue
		}
		t.Fatalf("chat rows remain: %+v", msgs)
	}
	kind := coachstore.MetricKindMoveGrade
	metrics, err := svc.Store.ListCoachingMetrics(context.Background(), st.Game.ID, &kind)
	if err != nil {
		t.Fatalf("metrics: %v", err)
	}
	if len(metrics) != 0 {
		t.Fatalf("metrics remain: %+v", metrics)
	}
	rehydrateSession(t, client)
	st2 := getStatus(t, client)
	if len(st2.CoachingCards) != 0 || len(st2.History) != 1 {
		t.Fatalf("reload snapshot cards/history = %d frames, %+v", len(st2.History), st2.CoachingCards)
	}
}

func TestLevelChangeReconfiguresOpponent(t *testing.T) {
	client := newPlayClient(t)
	rec := installRecordingOpponent(t, client)
	st := getStatus(t, client)
	st = client.PostJSON("/api/level", map[string]any{
		"generation": st.Generation,
		"level":      "club",
	}).AssertOK().JSON[coachsession.Status]()
	rec.reset()
	postMove(t, client, st.Generation, "e2e4")
	if len(rec.configureCalls) == 0 || len(rec.playCalls) == 0 {
		t.Fatalf("configure=%d play=%d", len(rec.configureCalls), len(rec.playCalls))
	}
	lastCfg := rec.configureCalls[len(rec.configureCalls)-1]
	lastPlay := rec.playCalls[len(rec.playCalls)-1]
	if lastCfg.Preset != "club" || lastPlay.Preset != "club" {
		t.Fatalf("configure/play preset = %q / %q, want club", lastCfg.Preset, lastPlay.Preset)
	}
}

func TestStaleGenerationRejected(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postMove(t, client, st.Generation, "e2e4")
	postMoveExpectStatus(t, client, st.Generation, "g1f3", http.StatusBadRequest)
}

func TestPGNParseable(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postMove(t, client, st.Generation, "e2e4")
	pgn := client.Get("/api/pgn").AssertOK().Body
	if _, err := chess.ParsePGN(strings.NewReader(pgn)); err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
}

func TestPlayStatusGameMetadataAndRuntimeFields(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	assertPlaySnapshotFields(t, st)
	if st.CoachDBPath != coachstore.MemoryPath {
		t.Fatalf("coach_db_path = %q, want in-memory", st.CoachDBPath)
	}
	if st.History[0].Ply != 0 {
		t.Fatal("expected ply 0 start frame")
	}
	if st.BoardEval.Terminal && st.BoardEval.CP == nil && st.BoardEval.Mate == nil {
		// non-terminal start is fine
	}
}

func TestTestingBootSucceedsWithoutStockfish(t *testing.T) {
	client := newPlayClient(t, laraveltest.Env(map[string]string{
		"STOCKFISH": "/nonexistent/stockfish",
	}))
	getStatus(t, client)
}

func TestGetProfileReturnsLearnerSummary(t *testing.T) {
	client := newPlayClient(t)
	ctx := client.Context()
	svc := services.From(ctx)
	now := coachstore.NowTimestamp()
	if err := svc.Store.CreateGame(ctx, &coachstore.Game{
		ID: "prof-completed", CreatedAt: now, UpdatedAt: now,
		HumanColor: "white", LevelKey: "beginner", Status: coachstore.GameStatusCompleted,
		Result: stringPtr("1-0"),
	}, ""); err != nil {
		t.Fatalf("create completed: %v", err)
	}
	planPly := int64(2)
	if err := svc.Store.RecordCoachingMetric(ctx, &coachstore.CoachingMetric{
		GameID: "prof-completed", Kind: coachstore.MetricKindPlanCheck, Ply: &planPly, CreatedAt: now,
	}); err != nil {
		t.Fatalf("plan_check metric: %v", err)
	}
	if err := svc.Store.RecordCoachingMetric(ctx, &coachstore.CoachingMetric{
		GameID: "prof-completed", Kind: coachstore.MetricKindGameSummary, CreatedAt: now,
	}); err != nil {
		t.Fatalf("summary metric: %v", err)
	}
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	ply := res.Grade.Ply
	if err := svc.Store.RecordCoachingMetric(ctx, &coachstore.CoachingMetric{
		GameID: res.Status.Game.ID, Kind: coachstore.MetricKindMoveGrade, Ply: &ply, CreatedAt: now,
	}); err != nil {
		t.Fatalf("move grade metric: %v", err)
	}

	prof := client.GetJSON("/api/profile").AssertOK().JSON[coachsession.ProfileResponse]()
	if prof.EstimatedElo == 0 || prof.RatingRd == 0 {
		t.Fatalf("learner profile fields missing: %+v", prof.LearnerProfile)
	}
	if prof.CompletedGames < 1 || prof.ActiveGames < 1 || prof.MoveGradeMetrics < 1 {
		t.Fatalf("counts: completed=%d active=%d move_grade=%d", prof.CompletedGames, prof.ActiveGames, prof.MoveGradeMetrics)
	}
	if prof.PlanCheckMetrics < 1 || prof.GameSummaryMetrics < 1 {
		t.Fatalf("counts: plan_check=%d game_summary=%d", prof.PlanCheckMetrics, prof.GameSummaryMetrics)
	}
}

func stringPtr(s string) *string { return &s }
