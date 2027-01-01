package coachsession

import (
	"context"
	"errors"
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/movetree"
)

func (s *ChessCoachSession) rejectIfSandboxFinishedLocked() error {
	if s.sandboxFinished && s.loaded != nil && s.loaded.Game.ActiveBranchID != coachstore.MainBranchID {
		return ErrSandboxFinished
	}
	return nil
}

func (s *ChessCoachSession) gameStartFEN() string {
	if s.loaded == nil {
		return coachstore.StandardStartFEN
	}
	for _, b := range s.loaded.Branches {
		if b.ID == coachstore.MainBranchID {
			if b.StartFEN != "" {
				return b.StartFEN
			}
			break
		}
	}
	return coachstore.StandardStartFEN
}

func (s *ChessCoachSession) onMainlineBranch() bool {
	return s.loaded == nil || s.loaded.Game.ActiveBranchID == coachstore.MainBranchID || s.loaded.Game.ActiveBranchID == ""
}

func (s *ChessCoachSession) activeForkPly() int {
	if s.onMainlineBranch() {
		return 0
	}
	return int(activeBranch(s.loaded).ForkPly)
}

func (s *ChessCoachSession) rebuildBoardFromHistory() error {
	g, err := buildChessGame(s.gameStartFEN(), s.history)
	if err != nil {
		return err
	}
	s.chessGame = g
	s.humanMoveCount = countHumanPlies(s.history, s.humanColor, s.gameStartFEN())
	s.refreshSandboxFinishedLocked()
	return nil
}

func (s *ChessCoachSession) refreshSandboxFinishedLocked() {
	if s.onMainlineBranch() {
		s.sandboxFinished = false
		return
	}
	row := activeBranch(s.loaded)
	if row.Result != nil && *row.Result != "" {
		s.sandboxFinished = true
		return
	}
	if s.chessGame != nil && s.chessGame.Outcome() != chess.NoOutcome {
		s.sandboxFinished = true
	}
}

func (s *ChessCoachSession) ensureMoveTree() error {
	if s.moveTree != nil {
		return nil
	}
	return s.reloadMoveTreeFromLoaded()
}

func (s *ChessCoachSession) reloadMoveTreeFromLoaded() error {
	if s.loaded == nil {
		return fmt.Errorf("coachsession: no loaded game")
	}
	start := s.gameStartFEN()
	tree := movetree.NewMoveTree(start)
	branches := make([]movetree.Branch, 0, len(s.loaded.Branches))
	for _, row := range s.loaded.Branches {
		b, err := movetree.BranchFromStore(row)
		if err != nil {
			return err
		}
		branches = append(branches, b)
	}
	active := s.loaded.Game.ActiveBranchID
	if active == "" {
		active = coachstore.MainBranchID
	}
	if err := tree.LoadBranches(branches, active); err != nil {
		return err
	}
	s.moveTree = tree
	return nil
}

func (s *ChessCoachSession) syncActiveHistoryToTree() error {
	if err := s.ensureMoveTree(); err != nil {
		return err
	}
	active := s.moveTree.Active()
	if active == nil {
		return ErrInvalidBranch
	}
	if active.ID == movetree.MainBranchID {
		s.moveTree.SetMainHistory(s.history)
		return nil
	}
	forkPly := active.ForkPly
	if forkPly < 0 {
		forkPly = 0
	}
	if forkPly > len(s.history) {
		forkPly = len(s.history)
	}
	active.HistoryUCI = append([]string(nil), s.history[forkPly:]...)
	return nil
}

func (s *ChessCoachSession) branchRowsFromTree() ([]coachstore.GameBranch, error) {
	if s.moveTree == nil {
		return nil, fmt.Errorf("coachsession: move tree missing")
	}
	gameID := s.loaded.Game.ID
	out := make([]coachstore.GameBranch, 0, len(s.moveTree.Forks())+1)
	main := s.moveTree.Main()
	out = append(out, branchRowWithOutcome(main.ToStore(gameID), s.loaded.Branches))
	for _, fork := range s.moveTree.Forks() {
		out = append(out, branchRowWithOutcome(fork.ToStore(gameID), s.loaded.Branches))
	}
	return out, nil
}

func branchRowWithOutcome(row coachstore.GameBranch, existing []coachstore.GameBranch) coachstore.GameBranch {
	for _, ex := range existing {
		if ex.ID == row.ID {
			row.Result = ex.Result
			row.Termination = ex.Termination
			break
		}
	}
	return row
}

func (s *ChessCoachSession) persistForkOutcomeLocked(ctx context.Context, result, termination string) error {
	if s.onMainlineBranch() {
		return nil
	}
	branchID := s.loaded.Game.ActiveBranchID
	for i := range s.loaded.Branches {
		if s.loaded.Branches[i].ID == branchID {
			r := result
			t := termination
			s.loaded.Branches[i].Result = &r
			s.loaded.Branches[i].Termination = &t
			if err := s.store.UpsertGameBranch(ctx, &s.loaded.Branches[i]); err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}

func mapMoveTreeError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, movetree.ErrForkLimit):
		return ErrForkLimit
	case errors.Is(err, movetree.ErrInvalidBranch):
		return ErrInvalidBranch
	case errors.Is(err, movetree.ErrInvalidForkPly):
		return ErrInvalidForkPly
	case errors.Is(err, movetree.ErrCannotDeleteMain):
		return ErrInvalidBranch
	default:
		return err
	}
}

// Fork creates a sandbox branch rooted at plyIndex on parentBranchID.
func (s *ChessCoachSession) Fork(
	ctx context.Context,
	generation int64,
	parentBranchID string,
	plyIndex int,
	label string,
	seedMoves []string,
) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return Status{}, ErrNoActiveGame
	}
	if parentBranchID == "" {
		return Status{}, ErrMissingParentBranchID
	}
	if err := s.syncActiveHistoryToTree(); err != nil {
		return Status{}, err
	}
	fork, err := s.moveTree.Fork(parentBranchID, plyIndex, label, seedMoves)
	if err != nil {
		return Status{}, mapMoveTreeError(err)
	}
	gameID := s.loaded.Game.ID
	row := fork.ToStore(gameID)
	if err := s.store.UpsertGameBranch(ctx, &row); err != nil {
		return Status{}, err
	}
	s.loaded.Branches = append(s.loaded.Branches, row)
	s.loaded.Game.ActiveBranchID = fork.ID
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return Status{}, err
	}
	full, err := s.moveTree.FullHistory(fork.ID)
	if err != nil {
		return Status{}, err
	}
	s.history = full
	if err := s.rebuildBoardFromHistory(); err != nil {
		return Status{}, err
	}
	if err := s.ensureOpponentRepliedAfterBranchLoad(ctx); err != nil {
		return Status{}, err
	}
	s.bumpGeneration()
	s.clearChatContext()
	if err := s.persistBranchSwitchDivider(ctx, forkSwitchDivider(fork.Label)); err != nil {
		return Status{}, err
	}
	return s.statusSnapshot(ctx)
}

// SwitchBranch loads another branch without changing stored histories.
func (s *ChessCoachSession) SwitchBranch(ctx context.Context, generation int64, branchID string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return Status{}, ErrNoActiveGame
	}
	if err := s.syncActiveHistoryToTree(); err != nil {
		return Status{}, err
	}
	prevActive := s.loaded.Game.ActiveBranchID
	if err := s.moveTree.Switch(branchID); err != nil {
		return Status{}, mapMoveTreeError(err)
	}
	rows, err := s.branchRowsFromTree()
	if err != nil {
		return Status{}, err
	}
	for _, row := range rows {
		if row.ID == prevActive || row.ID == branchID {
			if err := s.store.UpsertGameBranch(ctx, &row); err != nil {
				return Status{}, err
			}
		}
	}
	s.loaded.Branches = rows
	s.loaded.Game.ActiveBranchID = branchID
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return Status{}, err
	}
	full, err := s.moveTree.FullHistory(branchID)
	if err != nil {
		return Status{}, err
	}
	s.history = full
	if err := s.rebuildBoardFromHistory(); err != nil {
		return Status{}, err
	}
	if err := s.ensureOpponentRepliedAfterBranchLoad(ctx); err != nil {
		return Status{}, err
	}
	divider := mainlineReturnDivider()
	if branchID != coachstore.MainBranchID {
		if b := s.moveTree.Branch(branchID); b != nil {
			divider = forkSwitchDivider(b.Label)
		}
	}
	s.bumpGeneration()
	s.clearChatContext()
	if err := s.persistBranchSwitchDivider(ctx, divider); err != nil {
		return Status{}, err
	}
	return s.statusSnapshot(ctx)
}

// DeleteBranch removes a fork subtree and refreshes SQLite.
func (s *ChessCoachSession) DeleteBranch(ctx context.Context, generation int64, branchID string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return Status{}, ErrNoActiveGame
	}
	if branchID == coachstore.MainBranchID {
		return Status{}, ErrInvalidBranch
	}
	if err := s.syncActiveHistoryToTree(); err != nil {
		return Status{}, err
	}
	target := s.moveTree.Branch(branchID)
	if target == nil {
		return Status{}, ErrInvalidBranch
	}
	deletedLabel := target.Label
	activeBefore := s.loaded.Game.ActiveBranchID
	toDelete := s.moveTree.CollectDescendants(branchID)
	if err := s.moveTree.Delete(branchID); err != nil {
		return Status{}, mapMoveTreeError(err)
	}
	gameID := s.loaded.Game.ID
	for _, id := range toDelete {
		if err := s.store.DeleteGameBranch(ctx, gameID, id); err != nil {
			return Status{}, err
		}
	}
	removed := make(map[string]struct{}, len(toDelete))
	for _, id := range toDelete {
		removed[id] = struct{}{}
	}
	kept := s.loaded.Branches[:0]
	for _, b := range s.loaded.Branches {
		if _, drop := removed[b.ID]; drop {
			continue
		}
		kept = append(kept, b)
	}
	s.loaded.Branches = kept
	filteredPlans := s.loaded.Plans[:0]
	for _, p := range s.loaded.Plans {
		if _, drop := removed[p.BranchID]; drop {
			continue
		}
		filteredPlans = append(filteredPlans, p)
	}
	s.loaded.Plans = filteredPlans
	s.loaded.Chat = filterChatAfterBranchDelete(s.loaded.Chat, removed)

	activeAfter := s.moveTree.ActiveID()
	s.loaded.Game.ActiveBranchID = activeAfter
	rows, err := s.branchRowsFromTree()
	if err != nil {
		return Status{}, err
	}
	for _, row := range rows {
		if row.ID == activeBefore || row.ID == activeAfter {
			if err := s.store.UpsertGameBranch(ctx, &row); err != nil {
				return Status{}, err
			}
		}
	}
	s.loaded.Branches = rows
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return Status{}, err
	}
	full, err := s.moveTree.FullHistory(activeAfter)
	if err != nil {
		return Status{}, err
	}
	s.history = full
	if err := s.rebuildBoardFromHistory(); err != nil {
		return Status{}, err
	}
	if err := s.ensureOpponentRepliedAfterBranchLoad(ctx); err != nil {
		return Status{}, err
	}
	activeLost := false
	for _, id := range toDelete {
		if id == activeBefore {
			activeLost = true
			break
		}
	}
	divider := deleteForkDivider(deletedLabel, activeLost)
	s.bumpGeneration()
	s.clearChatContext()
	if err := s.persistBranchSwitchDivider(ctx, divider); err != nil {
		return Status{}, err
	}
	return s.statusSnapshot(ctx)
}

func filterChatAfterBranchDelete(chat []coachstore.ChatMessage, removed map[string]struct{}) []coachstore.ChatMessage {
	if len(removed) == 0 {
		return chat
	}
	out := chat[:0]
	for _, msg := range chat {
		if _, drop := removed[msg.BranchID]; drop {
			continue
		}
		out = append(out, msg)
	}
	return out
}