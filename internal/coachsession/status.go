package coachsession

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

// statusSnapshot builds the current play snapshot. Caller must hold s.mu.
func (s *ChessCoachSession) statusSnapshot(ctx context.Context) (Status, error) {
	pos := s.currentPosition()
	fen := ""
	if pos != nil {
		fen = pos.FEN()
	}
	humanIsWhite := s.humanColor == chess.White
	mat, _ := engine.MaterialSnapshot(fen)
	material := materialJSON(mat, humanIsWhite)

	boardEval, err := s.evaluateBoardEval(ctx, pos)
	if err != nil {
		return Status{}, err
	}

	history, lastMove, err := s.buildHistoryFrames(humanIsWhite)
	if err != nil {
		return Status{}, err
	}

	cards := s.mergeCoachCards()
	modelNames := cloneSlice(s.modelNames)
	defaultModel := s.llm.DefaultModel()
	activeModel := s.model
	if activeModel == "" {
		activeModel = defaultModel
	}

	levels := make([]LevelOption, 0, len(engine.LevelNames()))
	for _, key := range engine.LevelNames() {
		elo, _ := engine.TargetElo(key)
		levels = append(levels, LevelOption{Key: key, TargetElo: elo})
	}

	g := s.loaded.Game
	gameMeta := GameMeta{
		ID:             g.ID,
		LevelKey:       g.LevelKey,
		HumanColor:     humanColorString(s.humanColor),
		Status:         g.Status,
		Result:         g.Result,
		Termination:    g.Termination,
		CreatedAt:      g.CreatedAt,
		UpdatedAt:      g.UpdatedAt,
		ActiveBranchID: g.ActiveBranchID,
	}

	checkSquare := ""
	if pos != nil && pos.IsCheck() {
		checkSquare = kingSquare(pos)
	}

	forkPly, mainlinePrefix, sandboxResult, sandboxTerm := s.statusForkFields()

	canInteract := s.isActive() && isHumanTurn(pos, s.humanColor) && !s.sandboxFinished
	undo := s.undoEnabled() && !s.sandboxFinished
	canPlan := canInteract
	canOffer := s.canOfferDraw() && !s.sandboxFinished
	canHint := canInteract

	return Status{
		FEN:                fen,
		LegalMoves:         LegalMoveMap(pos),
		Generation:         s.generation,
		AllowAnswer:        s.allowAnswer,
		HumanColor:         humanColorString(s.humanColor),
		Status:             g.Status,
		Result:             g.Result,
		Termination:        g.Termination,
		Material:           material,
		BoardEval:          boardEval,
		Game:               gameMeta,
		ForkPly:            forkPly,
		MainlinePrefix:     mainlinePrefix,
		History:            history,
		SandboxFinished:    s.sandboxFinished && !s.onMainlineBranch(),
		SandboxResult:      sandboxResult,
		SandboxTermination: sandboxTerm,
		CoachingCards:      cards,
		Branches:           cloneSlice(s.loaded.Branches),
		Plans:              cloneSlice(s.loaded.Plans),
		Chat:               cloneSlice(s.loaded.Chat),
		UndoEnabled:        undo,
		CanOfferDraw:       canOffer,
		CanPlan:            canPlan,
		CanHint:            canHint,
		LastMove:           lastMove,
		CheckSquare:    checkSquare,
		LLMAPI:         s.runtime.LLMAPI,
		DefaultModel:   defaultModel,
		Model:          activeModel,
		Models:         modelNames,
		Levels:         levels,
		StockfishPath:  s.runtime.StockfishPath,
		StockfishFound: s.runtime.StockfishFound,
		CoachDBPath:    s.runtime.CoachDBPath,
	}, nil
}

// Status returns the play snapshot under the session lock.
func (s *ChessCoachSession) Status(ctx context.Context) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded == nil {
		return Status{}, ErrNoActiveGame
	}
	s.ensureModelNamesUnlocked(ctx)
	return s.statusSnapshot(ctx)
}

// InitialProps returns the same snapshot used for Inertia first paint.
func (s *ChessCoachSession) InitialProps(ctx context.Context) (Status, error) {
	return s.Status(ctx)
}

func (s *ChessCoachSession) evaluateBoardEval(ctx context.Context, pos *chess.Position) (BoardEval, error) {
	if pos == nil {
		return BoardEval{}, nil
	}
	ev, err := s.analysis.EvaluateBoard(ctx, pos, engine.DefaultAnalysisNodes)
	if err != nil {
		return BoardEval{}, err
	}
	out := BoardEval{Terminal: ev.Terminal}
	if ev.Score.CP != nil {
		cp := *ev.Score.CP
		out.CP = &cp
	}
	if ev.Score.Mate != nil {
		m := *ev.Score.Mate
		out.Mate = &m
	}
	if ev.Terminal {
		out.Outcome = ev.Outcome.String()
		out.Method = methodString(ev.Method)
	}
	return out, nil
}

func (s *ChessCoachSession) buildHistoryFrames(humanIsWhite bool) ([]HistoryFrame, *LastMove, error) {
	startFEN := s.gameStartFEN()
	pos, err := chess.ParseFEN(startFEN)
	if err != nil {
		return nil, nil, err
	}
	forkPly := s.activeForkPly()
	activeID := s.loaded.Game.ActiveBranchID
	if activeID == "" {
		activeID = coachstore.MainBranchID
	}
	onFork := !s.onMainlineBranch()

	frames := make([]HistoryFrame, 0, len(s.history)+1)
	startMat, _ := engine.MaterialSnapshot(startFEN)
	frames = append(frames, HistoryFrame{
		Ply:      0,
		FEN:      startFEN,
		Role:     frameRole(0, forkPly, onFork),
		BranchID: s.historyFrameBranchID(0, forkPly, onFork, activeID),
		Material: materialJSON(startMat, humanIsWhite),
	})
	codec := chess.UCI()
	sanEnc := chess.SAN()
	var last *LastMove
	for i, uci := range s.history {
		move, err := codec.Decode(pos, uci)
		if err != nil {
			return nil, nil, fmt.Errorf("history frame %d: %w", i+1, err)
		}
		sanText, _ := sanEnc.Encode(pos, move)
		next := pos.Update(move)
		fen := next.FEN()
		mat, _ := engine.MaterialSnapshot(fen)
		from := move.From().String()
		to := move.To().String()
		ply := i + 1
		frames = append(frames, HistoryFrame{
			Ply:      ply,
			FEN:      fen,
			SAN:      sanText,
			UCI:      uci,
			From:     from,
			To:       to,
			Role:     frameRole(ply, forkPly, onFork),
			BranchID: s.historyFrameBranchID(ply, forkPly, onFork, activeID),
			Material: materialJSON(mat, humanIsWhite),
		})
		last = &LastMove{From: from, To: to, UCI: uci, SAN: sanText}
		pos = next
	}
	return frames, last, nil
}

func frameRole(ply, forkPly int, onFork bool) string {
	if onFork && ply <= forkPly {
		return "prefix"
	}
	return "live"
}

func (s *ChessCoachSession) historyFrameBranchID(ply, forkPly int, onFork bool, activeID string) string {
	if !onFork || ply > forkPly {
		return activeID
	}
	return s.prefixOwnerBranchID(ply, activeID)
}

// prefixOwnerBranchID returns the branch that owns global ply in muted prefix UI.
// First-level fork prefix (ply <= parent fork_ply) is main; deeper prefix plies
// through a nested fork's fork_ply belong to the parent fork that played them.
func (s *ChessCoachSession) prefixOwnerBranchID(ply int, activeID string) string {
	child := branchRow(s.loaded, activeID)
	for child != nil && child.ID != coachstore.MainBranchID {
		parentID := coachstore.MainBranchID
		if child.ParentBranchID != nil && *child.ParentBranchID != "" {
			parentID = *child.ParentBranchID
		}
		if parentID == coachstore.MainBranchID {
			return coachstore.MainBranchID
		}
		parent := branchRow(s.loaded, parentID)
		if parent == nil {
			break
		}
		parentForkPly := int(parent.ForkPly)
		childForkPly := int(child.ForkPly)
		if ply > parentForkPly && ply <= childForkPly {
			return parentID
		}
		child = parent
	}
	return coachstore.MainBranchID
}

func branchRow(loaded *coachstore.LoadedGame, id string) *coachstore.GameBranch {
	if loaded == nil {
		return nil
	}
	for i := range loaded.Branches {
		if loaded.Branches[i].ID == id {
			return &loaded.Branches[i]
		}
	}
	return nil
}

func (s *ChessCoachSession) statusForkFields() (int, []HistoryFrame, *string, *string) {
	forkPly := s.activeForkPly()
	prefix := make([]HistoryFrame, 0)
	if !s.onMainlineBranch() {
		humanIsWhite := s.humanColor == chess.White
		frames, _, err := s.buildHistoryFrames(humanIsWhite)
		if err == nil && forkPly+1 <= len(frames) {
			prefix = append(prefix, frames[:forkPly+1]...)
			for i := range prefix {
				prefix[i].Role = "prefix"
			}
		}
	}
	var sandboxResult, sandboxTerm *string
	if !s.onMainlineBranch() {
		row := activeBranch(s.loaded)
		sandboxResult = row.Result
		sandboxTerm = row.Termination
	}
	return forkPly, prefix, sandboxResult, sandboxTerm
}

func kingSquare(pos *chess.Position) string {
	board := pos.Board()
	for sq := range board.Pieces(chess.King, pos.Turn()).Squares() {
		return sq.String()
	}
	return ""
}

func (s *ChessCoachSession) mergeCoachCards() []CoachCard {
	byPly := map[int64]*CoachCard{}
	for _, m := range s.metrics {
		if m.Kind != coachstore.MetricKindMoveGrade || m.Ply == nil {
			continue
		}
		ply := *m.Ply
		if metricBranchID(m) != s.coachCardBranchAtPly(ply) {
			continue
		}
		card := byPly[ply]
		if card == nil {
			card = &CoachCard{PlyIndex: ply}
			byPly[ply] = card
		}
		if m.GradeCode != nil {
			card.GradeCode = *m.GradeCode
		}
		card.LossCP = m.LossCP
		var detail gradeDetail
		if json.Unmarshal([]byte(m.DetailJSON), &detail) == nil {
			card.PlayedSAN = detail.PlayedSAN
			card.PlayedUCI = detail.PlayedUCI
		}
	}
	for _, msg := range s.loaded.Chat {
		if msg.Role == "divider" || msg.Role == "user" {
			continue
		}
		if msg.Role != "coach" {
			continue
		}
		switch coachUIActionKind(msg.UIActionsJSON) {
		case "plan_coach", "socratic_hint", "plan_chat", "legacy_visual", "coach_visual":
			continue
		}
		ply := msg.PlyIndex
		msgBranch := msg.BranchID
		if msgBranch == "" {
			msgBranch = coachstore.MainBranchID
		}
		if msgBranch != s.coachCardBranchAtPly(ply) {
			continue
		}
		card := byPly[ply]
		if card == nil {
			card = &CoachCard{PlyIndex: ply}
			byPly[ply] = card
		}
		card.Content = msg.Content
		card.Fallback = msg.Fallback != 0
		card.FallbackReason = msg.FallbackReason
	}
	out := make([]CoachCard, 0, len(byPly))
	for _, card := range byPly {
		out = append(out, *card)
	}
	sortCoachCards(out)
	return out
}

func sortCoachCards(cards []CoachCard) {
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			if cards[j].PlyIndex < cards[i].PlyIndex {
				cards[i], cards[j] = cards[j], cards[i]
			}
		}
	}
}

func (s *ChessCoachSession) undoEnabled() bool {
	if !s.isActive() {
		return false
	}
	forkPly := s.activeForkPly()
	if forkPly > 0 && len(s.history) <= forkPly {
		return false
	}
	return s.humanMoveCount >= 1
}

func (s *ChessCoachSession) canOfferDraw() bool {
	if !s.isActive() {
		return false
	}
	if s.plyCount() >= 20 {
		return true
	}
	if s.chessGame == nil {
		return false
	}
	for _, method := range s.chessGame.EligibleDraws() {
		switch method {
		case chess.ThreefoldRepetition, chess.FiftyMoveRule, chess.InsufficientMaterial:
			return true
		}
	}
	return false
}

// Profile returns the learner profile summary and optional runtime fields.
func (s *ChessCoachSession) Profile(ctx context.Context) (ProfileResponse, error) {
	s.mu.Lock()
	profile, counts, err := s.store.LearnerProfileWithCounts(ctx)
	if err != nil {
		s.mu.Unlock()
		return ProfileResponse{}, err
	}
	s.ensureModelNamesUnlocked(ctx)
	modelNames := cloneSlice(s.modelNames)
	activeModel := s.model
	if activeModel == "" {
		activeModel = s.llm.DefaultModel()
	}
	resp := ProfileResponse{
		LearnerProfile: *profile,
		ProfileCounts:  counts,
		StockfishPath:  s.runtime.StockfishPath,
		StockfishFound: s.runtime.StockfishFound,
		CoachDBPath:    s.runtime.CoachDBPath,
		LLMAPI:         s.runtime.LLMAPI,
		Model:          activeModel,
		Models:         modelNames,
	}
	s.mu.Unlock()
	return resp, nil
}
