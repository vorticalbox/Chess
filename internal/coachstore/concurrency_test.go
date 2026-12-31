package coachstore

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentWrites(t *testing.T) {
	store := openTestStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{
		ID:         "concurrent-game",
		HumanColor: "white",
		LevelKey:   "casual",
	}, "")

	const goroutines = 8
	const iterations = 5

	var wg sync.WaitGroup
	errCh := make(chan error, goroutines*iterations*3)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			branchID := fmt.Sprintf("fork-%d", id)
			for n := 0; n < iterations; n++ {
				branch := GameBranch{
					GameID:           "concurrent-game",
					ID:               branchID,
					ParentBranchID:   ptr(MainBranchID),
					ForkPly:          int64(id + 1),
					Label:            fmt.Sprintf("Fork %d iter %d", id, n),
					StartFEN:         StandardStartFEN,
					RootMovesUCIJSON: fmt.Sprintf(`["e2e4","n%d"]`, n),
					HistoryJSON:      fmt.Sprintf(`["iter-%d"]`, n),
				}
				if err := store.UpsertGameBranch(ctx, &branch); err != nil {
					errCh <- fmt.Errorf("goroutine %d upsert: %w", id, err)
					return
				}

				chat := ChatMessage{
					GameID:   "concurrent-game",
					BranchID: MainBranchID,
					FEN:      StandardStartFEN,
					Role:     "user",
					Content:  fmt.Sprintf("g%d-i%d", id, n),
				}
				if err := store.AppendChatMessage(ctx, &chat); err != nil {
					errCh <- fmt.Errorf("goroutine %d chat: %w", id, err)
					return
				}

				metric := CoachingMetric{
					GameID:     "concurrent-game",
					Kind:       MetricKindMoveGrade,
					Ply:        ptr[int64](int64(n)),
					DetailJSON: fmt.Sprintf(`{"g":%d,"i":%d}`, id, n),
				}
				if err := store.RecordCoachingMetric(ctx, &metric); err != nil {
					errCh <- fmt.Errorf("goroutine %d metric: %w", id, err)
					return
				}
			}
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent write: %v", err)
	}
	if t.Failed() {
		return
	}

	branches, err := store.ListGameBranches(ctx, "concurrent-game")
	if err != nil {
		t.Fatalf("ListGameBranches: %v", err)
	}
	if len(branches) != goroutines+1 {
		t.Fatalf("branch count = %d, want %d", len(branches), goroutines+1)
	}

	chat, err := store.ListChatMessages(ctx, "concurrent-game")
	if err != nil {
		t.Fatalf("ListChatMessages: %v", err)
	}
	if len(chat) != goroutines*iterations {
		t.Fatalf("chat count = %d, want %d", len(chat), goroutines*iterations)
	}

	metrics, err := store.ListCoachingMetrics(ctx, "concurrent-game", nil)
	if err != nil {
		t.Fatalf("ListCoachingMetrics: %v", err)
	}
	if len(metrics) != goroutines*iterations {
		t.Fatalf("metric count = %d, want %d", len(metrics), goroutines*iterations)
	}
}
