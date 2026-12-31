package feature_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/services"
)

func TestAutoResumeAcrossRestart(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	res := postMove(t, client1, st.Generation, "e2e4")
	gameID := res.Status.Game.ID

	svc := services.From(client1.Context())
	ctx := client1.Context()
	plan := coachstore.PlanBranch{
		ID:           "plan-resume",
		GameID:       gameID,
		BranchID:     coachstore.MainBranchID,
		PlyIndex:     1,
		StartFEN:     coachstore.StandardStartFEN,
		MovesUCIJSON: `["e2e4"]`,
		MovesSANJSON: `["e4"]`,
		Note:         "seat control",
		Holds:        1,
		ResultJSON:   `{}`,
		CreatedAt:    coachstore.NowTimestamp(),
	}
	if err := svc.Store.SavePlanBranch(ctx, &plan); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	chat := coachstore.ChatMessage{
		GameID:    gameID,
		BranchID:  coachstore.MainBranchID,
		PlyIndex:  1,
		FEN:       coachstore.StandardStartFEN,
		Role:      "user",
		Content:   "Why e4?",
		CreatedAt: coachstore.NowTimestamp(),
	}
	if err := svc.Store.AppendChatMessage(ctx, &chat); err != nil {
		t.Fatalf("append chat: %v", err)
	}

	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	if st2.Game.ID != gameID {
		t.Fatalf("game id %s != %s", st2.Game.ID, gameID)
	}
	if len(st2.History) != len(res.Status.History) {
		t.Fatalf("history len %d != %d", len(st2.History), len(res.Status.History))
	}
	if len(st2.Plans) == 0 || len(st2.Chat) == 0 {
		t.Fatalf("expected hydrated plans/chat, plans=%d chat=%d", len(st2.Plans), len(st2.Chat))
	}
	if len(st2.CoachingCards) == 0 || st2.CoachingCards[0].GradeCode == "" {
		t.Fatalf("expected grade card on resume: %+v", st2.CoachingCards)
	}
	assertPlaySnapshotFields(t, st2)
}

func TestLoadGameIncrementsGeneration(t *testing.T) {
	client := newPlayClient(t)
	ctx := client.Context()
	svc := services.From(ctx)
	now := coachstore.NowTimestamp()
	second := &coachstore.Game{
		ID: "saved-secondary", CreatedAt: now, UpdatedAt: now,
		HumanColor: "black", LevelKey: "club", Status: coachstore.GameStatusActive,
	}
	if err := svc.Store.CreateGame(ctx, second, ""); err != nil {
		t.Fatalf("create second game: %v", err)
	}
	branch := coachstore.GameBranch{
		GameID: second.ID, ID: coachstore.MainBranchID,
		StartFEN: coachstore.StandardStartFEN, HistoryJSON: `["e2e4"]`,
		Label: coachstore.MainBranchLabel,
	}
	if err := svc.Store.UpsertGameBranch(ctx, &branch); err != nil {
		t.Fatalf("branch: %v", err)
	}
	plan := coachstore.PlanBranch{
		ID: "plan-load", GameID: second.ID, BranchID: coachstore.MainBranchID,
		PlyIndex: 1, StartFEN: coachstore.StandardStartFEN,
		MovesUCIJSON: `["e2e4"]`, MovesSANJSON: `["e4"]`,
		CreatedAt: now,
	}
	if err := svc.Store.SavePlanBranch(ctx, &plan); err != nil {
		t.Fatalf("plan: %v", err)
	}
	if err := svc.Store.AppendChatMessage(ctx, &coachstore.ChatMessage{
		GameID: second.ID, BranchID: coachstore.MainBranchID, PlyIndex: 1,
		FEN: coachstore.StandardStartFEN, Role: "user", Content: "load me",
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("chat: %v", err)
	}
	ply := int64(1)
	if err := svc.Store.RecordCoachingMetric(ctx, &coachstore.CoachingMetric{
		GameID: second.ID, Kind: coachstore.MetricKindMoveGrade, Ply: &ply,
		GradeCode: strPtr("good"), CreatedAt: now,
	}); err != nil {
		t.Fatalf("metric: %v", err)
	}

	st := getStatus(t, client)
	genBefore := st.Generation
	st = client.PostJSON("/api/games/load", map[string]any{
		"generation": st.Generation,
		"game_id":    second.ID,
	}).AssertOK().JSON[coachsession.Status]()
	if st.Generation <= genBefore {
		t.Fatalf("generation %d should exceed %d", st.Generation, genBefore)
	}
	if st.Game.ID != second.ID || st.Game.LevelKey != "club" {
		t.Fatalf("loaded game metadata: %+v", st.Game)
	}
	if len(st.Plans) == 0 || len(st.Chat) == 0 {
		t.Fatal("expected aggregate round-trip")
	}
	if len(st.CoachingCards) == 0 {
		t.Fatal("expected grade cards after load")
	}
	client.GetJSON("/api/games").AssertOK()
}

func strPtr(s string) *string { return &s }