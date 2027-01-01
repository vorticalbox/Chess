package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/planchat"
)

const (
	positionDividerContent = "Position changed — new chat context"
	maxChatContextTurns    = 8
)

func forkSwitchDivider(label string) string {
	return fmt.Sprintf(`Switched to fork "%s" — new chat context`, label)
}

func mainlineReturnDivider() string {
	return "Returned to mainline — new chat context"
}

func deleteForkDivider(label string, returnedToMain bool) string {
	if returnedToMain {
		return fmt.Sprintf(`Deleted fork "%s" — returned to mainline — new chat context`, label)
	}
	return fmt.Sprintf(`Deleted fork "%s" — new chat context`, label)
}

type chatContext struct {
	Generation int64
	FEN        string
	BranchID   string
	Turns      []planchat.ChatTurn
}

func (s *ChessCoachSession) clearChatContext() {
	s.chatCtx = chatContext{}
}

func (s *ChessCoachSession) syncChatContextMetadata() {
	if s.loaded == nil {
		s.clearChatContext()
		return
	}
	pos := s.currentPosition()
	fen := ""
	if pos != nil {
		fen = pos.FEN()
	}
	s.chatCtx.Generation = s.generation
	s.chatCtx.FEN = fen
	s.chatCtx.BranchID = chatBranchID(s.loaded.Game.ActiveBranchID)
}

func (s *ChessCoachSession) seedChatContextFromLoaded() {
	s.chatCtx.Turns = nil
	if s.loaded == nil {
		return
	}
	pos := s.currentPosition()
	fen := ""
	if pos != nil {
		fen = pos.FEN()
	}
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	s.chatCtx.Generation = s.generation
	s.chatCtx.FEN = fen
	s.chatCtx.BranchID = branchID

	lastDividerIdx := -1
	for i, msg := range s.loaded.Chat {
		if msg.Role == "divider" && msg.BranchID == branchID && msg.FEN == fen {
			lastDividerIdx = i
		}
	}
	start := 0
	if lastDividerIdx >= 0 {
		start = lastDividerIdx + 1
	}
	for i := start; i < len(s.loaded.Chat); i++ {
		msg := s.loaded.Chat[i]
		if msg.BranchID != branchID || msg.FEN != fen {
			continue
		}
		if msg.Role == "divider" {
			continue
		}
		if msg.Role == "coach" {
			kind := coachUIActionKind(msg.UIActionsJSON)
			if kind == "plan_coach" || kind == "socratic_hint" {
				continue
			}
		}
		if msg.Role == "user" || msg.Role == "coach" {
			s.appendChatContextTurnUnlocked(msg.Role, msg.Content)
		}
	}
}

func (s *ChessCoachSession) appendChatContextTurnUnlocked(role, content string) {
	role = strings.TrimSpace(role)
	content = strings.TrimSpace(content)
	if role == "" || content == "" {
		return
	}
	s.chatCtx.Turns = append(s.chatCtx.Turns, planchat.ChatTurn{Role: role, Content: content})
	if len(s.chatCtx.Turns) > maxChatContextTurns {
		s.chatCtx.Turns = s.chatCtx.Turns[len(s.chatCtx.Turns)-maxChatContextTurns:]
	}
}

func (s *ChessCoachSession) chatContextTurnsCopy() []planchat.ChatTurn {
	return cloneSlice(s.chatCtx.Turns)
}

// rollbackLastPlanChatUserTurnLocked removes the user row for an aborted PlanChat
// turn from SQLite, loaded.Chat, and chatContext. Caller must hold s.mu.
func (s *ChessCoachSession) rollbackLastPlanChatUserTurnLocked(ctx context.Context, userMsgID int64) error {
	if userMsgID == 0 {
		return fmt.Errorf("coachsession: plan chat rollback missing message id")
	}
	if err := s.store.DeleteChatMessageByID(ctx, userMsgID); err != nil {
		return err
	}
	for i := len(s.loaded.Chat) - 1; i >= 0; i-- {
		if s.loaded.Chat[i].ID == userMsgID {
			s.loaded.Chat = append(s.loaded.Chat[:i], s.loaded.Chat[i+1:]...)
			break
		}
	}
	n := len(s.chatCtx.Turns)
	if n > 0 && s.chatCtx.Turns[n-1].Role == "user" {
		s.chatCtx.Turns = s.chatCtx.Turns[:n-1]
	}
	return nil
}

func (s *ChessCoachSession) persistPositionDivider(ctx context.Context) error {
	if s.loaded == nil {
		return nil
	}
	pos := s.currentPosition()
	if pos == nil {
		return nil
	}
	fen := pos.FEN()
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	ply := int64(len(s.history))
	msg := &coachstore.ChatMessage{
		GameID:        s.loaded.Game.ID,
		BranchID:      branchID,
		PlyIndex:      ply,
		FEN:           fen,
		Role:          "divider",
		Content:       positionDividerContent,
		UIActionsJSON: "[]",
		CreatedAt:     coachstore.NowTimestamp(),
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)
	s.chatCtx.Generation = s.generation
	s.chatCtx.FEN = fen
	s.chatCtx.BranchID = branchID
	s.chatCtx.Turns = nil
	return nil
}

func (s *ChessCoachSession) persistBranchSwitchDivider(ctx context.Context, content string) error {
	if s.loaded == nil {
		return nil
	}
	pos := s.currentPosition()
	if pos == nil {
		return nil
	}
	fen := pos.FEN()
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	ply := int64(len(s.history))
	msg := &coachstore.ChatMessage{
		GameID:        s.loaded.Game.ID,
		BranchID:      branchID,
		PlyIndex:      ply,
		FEN:           fen,
		Role:          "divider",
		Content:       content,
		UIActionsJSON: "[]",
		CreatedAt:     coachstore.NowTimestamp(),
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)
	s.chatCtx.Generation = s.generation
	s.chatCtx.FEN = fen
	s.chatCtx.BranchID = branchID
	s.chatCtx.Turns = nil
	return nil
}