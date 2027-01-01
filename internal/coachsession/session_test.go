package coachsession

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

func TestNewSessionCreatesBeginnerGame(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.FEN == "" || st.Game.LevelKey != "beginner" {
		t.Fatalf("unexpected status: %+v", st)
	}
	if len(st.Material.WhiteCaptured) != 0 || st.Material.MaterialDelta != 0 {
		t.Fatalf("material: %+v", st.Material)
	}
	if st.BoardEval.CP == nil && st.BoardEval.Mate == nil && !st.BoardEval.Terminal {
		// fake engine returns cp
	}
	if st.CoachingCards == nil {
		t.Fatal("coaching_cards should be non-nil slice")
	}
}

func TestPlayMoveGradesAndReplies(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("play: %v", err)
	}
	if res.Grade.Code == "" || res.Grade.Ply != 1 {
		t.Fatalf("grade: %+v", res.Grade)
	}
	if len(res.Status.History) < 2 {
		t.Fatalf("history len = %d, want >=2 after reply", len(res.Status.History))
	}
}

func TestUndoTrimsChatAndMetrics(t *testing.T) {
	store := openTestCoachStore(t)
	llm := coachllm.NewFakeCoachLLM()
	s := newTestSession(t, store, llm)
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	card, err := s.MoveCoach(context.Background(), res.Status.Generation, 1)
	if err != nil {
		t.Fatalf("coach: %v", err)
	}
	if card.Content == "" {
		t.Fatal("expected coach content")
	}
	gen = res.Status.Generation
	st, err := s.Undo(context.Background(), gen)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(st.CoachingCards) != 0 {
		t.Fatalf("expected trimmed cards, got %+v", st.CoachingCards)
	}
	msgs, err := store.ListChatMessages(context.Background(), st.Game.ID)
	if err != nil {
		t.Fatalf("list chat: %v", err)
	}
	for _, msg := range msgs {
		if msg.Role == "divider" && msg.Content == positionDividerContent {
			continue
		}
		t.Fatalf("chat not trimmed: %+v", msgs)
	}
	kind := coachstore.MetricKindMoveGrade
	metrics, err := store.ListCoachingMetrics(context.Background(), st.Game.ID, &kind)
	if err != nil {
		t.Fatalf("metrics: %v", err)
	}
	if len(metrics) != 0 {
		t.Fatalf("metrics not trimmed: %+v", metrics)
	}
}

func TestResumeRebuildsGradeCards(t *testing.T) {
	store := openTestCoachStore(t)
	llm := coachllm.NewFakeCoachLLM()
	s1 := newTestSession(t, store, llm)
	gen := s1.Generation()
	res, err := s1.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	gameID := res.Status.Game.ID

	s2, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, llm)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	st, err := s2.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.Game.ID != gameID {
		t.Fatalf("game id %s != %s", st.Game.ID, gameID)
	}
	if len(st.CoachingCards) == 0 || st.CoachingCards[0].GradeCode == "" {
		t.Fatalf("expected grade card after resume: %+v", st.CoachingCards)
	}
}

func TestLevelChangeReconfiguresOpponent(t *testing.T) {
	store := openTestCoachStore(t)
	rec := newRecordingOpponent(engine.NewFakeOpponentEngine())
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), rec, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	gen := s.Generation()
	_, err = s.SetLevel(context.Background(), gen, "club")
	if err != nil {
		t.Fatalf("set level: %v", err)
	}
	rec.reset()
	gen = s.Generation()
	_, err = s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	if len(rec.configureCalls) == 0 {
		t.Fatal("expected Configure before opponent reply")
	}
	last := rec.configureCalls[len(rec.configureCalls)-1]
	if last.Preset != "club" {
		t.Fatalf("configure preset = %q, want club", last.Preset)
	}
	if len(rec.playCalls) == 0 {
		t.Fatal("expected PlayMove")
	}
	if rec.configureCalls[len(rec.configureCalls)-1].Preset != rec.playCalls[len(rec.playCalls)-1].Preset {
		t.Fatal("expected Configure immediately before PlayMove with same preset")
	}
}

func TestMoveCoachFallbackWithoutLLM(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	card, err := s.MoveCoach(context.Background(), res.Status.Generation, 1)
	if err != nil {
		t.Fatalf("coach: %v", err)
	}
	if !card.Fallback || card.FallbackReason == "" || card.Content == "" {
		t.Fatalf("expected fallback card: %+v", card)
	}
}

func TestNewGameUnmovedWithCoachContentStartsFreshAfterResume(t *testing.T) {
	store := openTestCoachStore(t)
	llm := coachllm.NewFakeCoachLLM()
	s := newTestSession(t, store, llm)
	ctx := context.Background()
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	oldID := st.Game.ID
	s.mu.Lock()
	unmoved := len(s.history) == 0
	s.mu.Unlock()
	if !unmoved {
		t.Fatalf("expected unmoved mainline, plies=%d", len(s.history))
	}
	if _, err := s.CheckPlan(ctx, st.Generation, []string{"e2e4"}, "opening idea"); err != nil {
		t.Fatalf("plan check: %v", err)
	}
	if _, err := s.PlanChat(ctx, st.Generation, st.FEN, "How should I develop?", "", false); err != nil {
		t.Fatalf("plan chat: %v", err)
	}
	oldLoaded, err := store.LoadGame(ctx, oldID)
	if err != nil {
		t.Fatalf("load old game: %v", err)
	}
	if len(oldLoaded.Chat) == 0 || len(oldLoaded.Plans) == 0 {
		t.Fatalf("setup: old game chat=%d plans=%d", len(oldLoaded.Chat), len(oldLoaded.Plans))
	}
	gen := s.Generation()
	st, err = s.NewGame(ctx, gen, "white", "beginner")
	if err != nil {
		t.Fatalf("new game: %v", err)
	}
	if st.Game.ID == oldID {
		t.Fatalf("expected new game_id, still %s", oldID)
	}
	if len(st.Chat) != 0 || len(st.Plans) != 0 {
		t.Fatalf("new game should have empty coach data chat=%d plans=%d", len(st.Chat), len(st.Plans))
	}
	msgs, err := store.ListChatMessages(ctx, st.Game.ID)
	if err != nil {
		t.Fatalf("list chat: %v", err)
	}
	if len(msgs) != 0 {
		t.Fatalf("persisted chat on new game: %+v", msgs)
	}
	plans, err := store.ListPlanBranches(ctx, st.Game.ID, nil)
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	if len(plans) != 0 {
		t.Fatalf("persisted plans on new game: %+v", plans)
	}

	s2, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, llm)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	resumed, err := s2.Status(ctx)
	if err != nil {
		t.Fatalf("status after resume: %v", err)
	}
	if resumed.Game.ID != st.Game.ID {
		t.Fatalf("resume game %s != active %s", resumed.Game.ID, st.Game.ID)
	}
	abandoned, err := store.LoadGame(ctx, oldID)
	if err != nil {
		t.Fatalf("load abandoned game: %v", err)
	}
	if abandoned.Game.Status != coachstore.GameStatusAbandoned {
		t.Fatalf("old game status %q want abandoned", abandoned.Game.Status)
	}
	if len(resumed.Chat) != 0 || len(resumed.Plans) != 0 {
		t.Fatalf("resumed chat=%d plans=%d, want empty", len(resumed.Chat), len(resumed.Plans))
	}
	stillOld, err := store.LoadGame(ctx, oldID)
	if err != nil {
		t.Fatalf("reload old game: %v", err)
	}
	if len(stillOld.Chat) != len(oldLoaded.Chat) || len(stillOld.Plans) != len(oldLoaded.Plans) {
		t.Fatalf("old game rows changed chat %d->%d plans %d->%d",
			len(oldLoaded.Chat), len(stillOld.Chat), len(oldLoaded.Plans), len(stillOld.Plans))
	}
}

func TestNewGameUnmovedWithoutCoachContentReusesGameID(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	oldID := st.Game.ID
	st, err = s.NewGame(ctx, st.Generation, "white", "intermediate")
	if err != nil {
		t.Fatalf("new game: %v", err)
	}
	if st.Game.ID != oldID {
		t.Fatalf("game id %s -> %s, want reuse", oldID, st.Game.ID)
	}
	if st.Game.LevelKey != "intermediate" {
		t.Fatalf("level %q", st.Game.LevelKey)
	}
}

func TestNewGameBlackEngineOpens(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	st, err := s.NewGame(context.Background(), gen, "black", "beginner")
	if err != nil {
		t.Fatalf("new game: %v", err)
	}
	if st.HumanColor != "black" {
		t.Fatalf("human color %q", st.HumanColor)
	}
	if len(st.History) < 1 {
		t.Fatal("expected engine opening move")
	}
	if st.UndoEnabled {
		t.Fatal("undo should be disabled until human moves")
	}
}

func TestExportPGNParseable(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	_, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	pgn, err := s.ExportPGN()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if _, err := chess.ParsePGN(strings.NewReader(pgn)); err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
}

func openTestCoachStore(t *testing.T) coachstore.CoachStore {
	t.Helper()
	store, err := coachstore.Open(coachstore.Options{Path: coachstore.MemoryPath})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Close(context.Background())
	})
	return store
}

func newTestSession(t *testing.T, store coachstore.CoachStore, llm coachllm.CoachLLM) *ChessCoachSession {
	t.Helper()
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, llm)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	if err := s.opponent.Configure(context.Background(), mustPreset(t, "beginner")); err != nil {
		t.Fatalf("configure: %v", err)
	}
	return s
}

func mustPreset(t *testing.T, level string) engine.OpponentConfig {
	t.Helper()
	cfg, err := engine.PresetConfig(level)
	if err != nil {
		t.Fatalf("preset: %v", err)
	}
	return cfg
}

type recordingOpponent struct {
	inner          engine.OpponentEngine
	configureCalls []engine.OpponentConfig
	playCalls      []engine.OpponentConfig
}

func newRecordingOpponent(inner engine.OpponentEngine) *recordingOpponent {
	return &recordingOpponent{inner: inner}
}

func (r *recordingOpponent) reset() {
	r.configureCalls = nil
	r.playCalls = nil
}

func (r *recordingOpponent) Configure(ctx context.Context, cfg engine.OpponentConfig) error {
	r.configureCalls = append(r.configureCalls, cfg)
	if fo, ok := r.inner.(*engine.FakeOpponentEngine); ok {
		_ = fo
	}
	return r.inner.Configure(ctx, cfg)
}

func (r *recordingOpponent) PlayMove(ctx context.Context, pos *chess.Position, cfg *engine.OpponentConfig) (engine.OpponentMoveResult, error) {
	if cfg != nil {
		r.playCalls = append(r.playCalls, *cfg)
	}
	return r.inner.PlayMove(ctx, pos, cfg)
}

func (r *recordingOpponent) Close() error { return r.inner.Close() }

type scriptedOpponent struct {
	inner  engine.OpponentEngine
	script []string
	step   int
}

func newScriptedOpponent(inner engine.OpponentEngine, script ...string) *scriptedOpponent {
	return &scriptedOpponent{inner: inner, script: script}
}

func (o *scriptedOpponent) Configure(ctx context.Context, cfg engine.OpponentConfig) error {
	return o.inner.Configure(ctx, cfg)
}

func (o *scriptedOpponent) PlayMove(ctx context.Context, pos *chess.Position, cfg *engine.OpponentConfig) (engine.OpponentMoveResult, error) {
	if o.step < len(o.script) {
		uci := o.script[o.step]
		o.step++
		move, err := chess.UCI().Decode(pos, uci)
		if err != nil || !pos.IsLegal(move) {
			return engine.OpponentMoveResult{}, err
		}
		return engine.OpponentMoveResult{Move: &move}, nil
	}
	return o.inner.PlayMove(ctx, pos, cfg)
}

func (o *scriptedOpponent) Close() error { return o.inner.Close() }

func TestFoolsMateCompletesAndBlocksMoves(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "d8h4")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	gen := s.Generation()
	for _, uci := range []string{"f2f3", "g2g4"} {
		res, err := s.PlayMove(context.Background(), gen, uci)
		if err != nil {
			t.Fatalf("play %s: %v", uci, err)
		}
		gen = res.Status.Generation
	}
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.Status != coachstore.GameStatusCompleted {
		t.Fatalf("status = %q, want completed", st.Status)
	}
	if st.Termination == nil || *st.Termination != "checkmate" {
		t.Fatalf("termination = %v, want checkmate", st.Termination)
	}
	if st.Result == nil || *st.Result != "0-1" {
		t.Fatalf("result = %v, want 0-1", st.Result)
	}
	_, err = s.PlayMove(context.Background(), gen, "e2e4")
	if !errors.Is(err, ErrGameCompleted) {
		t.Fatalf("expected ErrGameCompleted, got %v", err)
	}
}

func TestResignSetsCorrectResult(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	st, err := s.Resign(context.Background(), gen)
	if err != nil {
		t.Fatalf("resign: %v", err)
	}
	if st.Status != coachstore.GameStatusCompleted {
		t.Fatal("expected completed")
	}
	if st.Result == nil || *st.Result != "0-1" {
		t.Fatalf("result = %v, want 0-1 for white resign", st.Result)
	}
}

func TestDrawDeclinedBeforeTwentyPlies(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.CanOfferDraw {
		t.Fatal("expected can_offer_draw false before 20 plies without automatic claim")
	}
	res, err := s.Draw(context.Background(), gen)
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if res.Accepted {
		t.Fatal("expected draw declined before 20 plies")
	}
	if res.Status.CanOfferDraw {
		t.Fatal("expected can_offer_draw false after declined mutual offer")
	}
}

func TestCanOfferDrawThreefoldBeforeTwentyPlies(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	seed := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8"}
	loaded, err := store.LoadGame(ctx, st.Game.ID)
	if err != nil {
		t.Fatalf("load game: %v", err)
	}
	for i := range loaded.Branches {
		if loaded.Branches[i].ID == coachstore.MainBranchID {
			loaded.Branches[i].HistoryJSON = encodeHistoryJSON(seed)
			if err := store.UpsertGameBranch(ctx, &loaded.Branches[i]); err != nil {
				t.Fatalf("upsert branch: %v", err)
			}
			break
		}
	}
	loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := store.SaveGame(ctx, &loaded.Game); err != nil {
		t.Fatalf("save game: %v", err)
	}
	st, err = s.LoadGame(ctx, s.Generation(), st.Game.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(st.History) >= 20 {
		t.Fatalf("history len = %d, want <20", len(st.History))
	}
	if !st.CanOfferDraw {
		t.Fatal("expected can_offer_draw true for claimable threefold before 20 plies")
	}
	if st.Status != coachstore.GameStatusActive {
		t.Fatalf("status = %q, want active until draw is claimed", st.Status)
	}
}

func TestStaleGenerationRejected(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	_, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	_, err = s.PlayMove(context.Background(), gen, "g1f3")
	if !errors.Is(err, ErrStaleGeneration) {
		t.Fatalf("expected stale generation, got %v", err)
	}
}

func TestProfileReturnsLearnerSummary(t *testing.T) {
	store := openTestCoachStore(t)
	ctx := context.Background()
	now := coachstore.NowTimestamp()
	if err := store.CreateGame(ctx, &coachstore.Game{
		ID: "prof-done", CreatedAt: now, UpdatedAt: now,
		HumanColor: "white", LevelKey: "beginner", Status: coachstore.GameStatusCompleted,
	}, ""); err != nil {
		t.Fatalf("create completed: %v", err)
	}
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	ply := res.Grade.Ply
	if err := store.RecordCoachingMetric(ctx, &coachstore.CoachingMetric{
		GameID: res.Status.Game.ID, Kind: coachstore.MetricKindMoveGrade, Ply: &ply,
	}); err != nil {
		t.Fatalf("metric: %v", err)
	}
	profile, err := s.Profile(ctx)
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if profile.EstimatedElo == 0 {
		t.Fatal("expected estimated_elo on profile")
	}
	if profile.CompletedGames < 1 || profile.ActiveGames < 1 || profile.MoveGradeMetrics < 1 {
		t.Fatalf("counts: completed=%d active=%d move_grade=%d", profile.CompletedGames, profile.ActiveGames, profile.MoveGradeMetrics)
	}
}

func TestStatusReturnsDuringSlowMoveCoach(t *testing.T) {
	store := openTestCoachStore(t)
	block := make(chan struct{})
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		<-block
		return coachllm.ChatResponse{Content: "Nice tempo on e4."}, nil
	}
	s := newTestSession(t, store, llm)
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	coachPly := res.Grade.Ply
	coachGen := res.Status.Generation
	done := make(chan error, 1)
	go func() {
		_, err := s.MoveCoach(context.Background(), coachGen, coachPly)
		done <- err
	}()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case <-deadline:
			close(block)
			t.Fatal("Status blocked while MoveCoach waited on Chat")
		default:
		}
		stErr := make(chan error, 1)
		go func() {
			_, err := s.Status(context.Background())
			stErr <- err
		}()
		select {
		case err := <-stErr:
			if err != nil {
				close(block)
				t.Fatalf("status: %v", err)
			}
			close(block)
			if err := <-done; err != nil {
				t.Fatalf("coach: %v", err)
			}
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func TestMoveCoachEmptyAfterStripUsesTemplateReason(t *testing.T) {
	store := openTestCoachStore(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{Content: "<think>hmm</think>"}, nil
	}
	s := newTestSession(t, store, llm)
	gen := s.Generation()
	res, err := s.PlayMove(context.Background(), gen, "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	card, err := s.MoveCoach(context.Background(), res.Status.Generation, 1)
	if err != nil {
		t.Fatalf("coach: %v", err)
	}
	if !card.Fallback || card.FallbackReason != "empty_after_strip" {
		t.Fatalf("expected empty_after_strip fallback: %+v", card)
	}
	if card.Content == "" {
		t.Fatal("expected deterministic template content")
	}
}

func TestListModelsNotHeldUnderPlayMutex(t *testing.T) {
	store := openTestCoachStore(t)
	block := make(chan struct{})
	llm := coachllm.NewFakeCoachLLM()
	llm.ListModelsFn = func(ctx context.Context) ([]coachllm.ModelInfo, error) {
		<-block
		return []coachllm.ModelInfo{{Name: "fake-model", ID: "fake-model"}}, nil
	}
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, llm)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := s.Status(context.Background()); err != nil {
			t.Errorf("status: %v", err)
		}
	}()
	time.Sleep(30 * time.Millisecond)
	gen := s.Generation()
	if _, err := s.PlayMove(context.Background(), gen, "e2e4"); err != nil {
		close(block)
		t.Fatalf("play blocked on list models: %v", err)
	}
	close(block)
	wg.Wait()
}
