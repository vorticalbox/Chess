package coachstore

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// AppendChatMessage inserts a chat_messages row. Empty CreatedAt is filled
// with the current RFC3339 UTC timestamp. Empty BranchID, UIActionsJSON, and
// FallbackReason receive the schema defaults "main", "[]", and "".
func (s *Store) AppendChatMessage(ctx context.Context, msg *ChatMessage) error {
	if msg == nil {
		return fmt.Errorf("coachstore: chat message is nil")
	}

	ctx = s.Context(ctx)
	if msg.CreatedAt == "" {
		msg.CreatedAt = NowTimestamp()
	}
	if msg.BranchID == "" {
		msg.BranchID = MainBranchID
	}
	if msg.UIActionsJSON == "" {
		msg.UIActionsJSON = "[]"
	}

	return model.Create(ctx, msg)
}

// DeleteChatMessageByID removes one chat_messages row by primary key.
func (s *Store) DeleteChatMessageByID(ctx context.Context, id int64) error {
	if id == 0 {
		return fmt.Errorf("coachstore: chat message id is required")
	}
	ctx = s.Context(ctx)
	return model.Delete(ctx, &ChatMessage{ID: id})
}

// ListChatMessages returns every chat_messages row for gameID, ordered by id ASC.
func (s *Store) ListChatMessages(ctx context.Context, gameID string) ([]ChatMessage, error) {
	ctx = s.Context(ctx)
	return model.Query[ChatMessage]().
		WhereEq("game_id", gameID).
		OrderBy("id").
		Get(ctx)
}

// GameHasPersistedCoachContent reports whether gameID has any chat_messages or
// plan_branches rows. Used when resetting an unmoved board so coach history
// is not resurrected on resume.
func (s *Store) GameHasPersistedCoachContent(ctx context.Context, gameID string) (bool, error) {
	ctx = s.Context(ctx)
	_, err := model.Query[ChatMessage]().
		WhereEq("game_id", gameID).
		First(ctx)
	if err == nil {
		return true, nil
	}
	if !db.IsNotFound(err) {
		return false, err
	}
	_, err = model.Query[PlanBranch]().
		WhereEq("game_id", gameID).
		First(ctx)
	if err == nil {
		return true, nil
	}
	if db.IsNotFound(err) {
		return false, nil
	}
	return false, err
}
