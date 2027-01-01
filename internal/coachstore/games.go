package coachstore

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// LatestActiveGame returns the full aggregate for the active game with the
// newest updated_at (tie-break id DESC). Completed and reserved abandoned
// games are ignored. A missing active game returns an error that
// db.IsNotFound matches.
func (s *Store) LatestActiveGame(ctx context.Context) (*LoadedGame, error) {
	ctx = s.Context(ctx)

	game, err := model.Query[Game]().
		WhereEq("status", GameStatusActive).
		OrderByDesc("updated_at").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		return nil, err
	}

	return s.loadGame(ctx, game.ID)
}

// ListGames returns every games row, newest updated_at first.
func (s *Store) ListGames(ctx context.Context) ([]Game, error) {
	ctx = s.Context(ctx)

	return model.Query[Game]().
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Get(ctx)
}

// LoadGame returns the games row plus every branch, plan, and chat message
// for gameID. Chat is ordered by id ASC. A missing game returns an error
// that db.IsNotFound matches.
func (s *Store) LoadGame(ctx context.Context, gameID string) (*LoadedGame, error) {
	ctx = s.Context(ctx)
	return s.loadGame(ctx, gameID)
}

// SaveGame upserts a games row by id, fills empty timestamps, and always
// refreshes updated_at as RFC3339 UTC. Status is stored as supplied,
// including reserved abandoned.
func (s *Store) SaveGame(ctx context.Context, game *Game) error {
	if game == nil {
		return fmt.Errorf("coachstore: SaveGame requires a game")
	}

	ctx = s.Context(ctx)
	fillGameTimestamps(game, true)

	_, err := model.Find[Game](ctx, game.ID)
	if db.IsNotFound(err) {
		return model.Create(ctx, game)
	}
	if err != nil {
		return err
	}

	return model.Save(ctx, game)
}

// CreateGame inserts the games row and the required mainline branch in one
// db.Transaction. startFEN is the optional start-position override: pass ""
// to store StandardStartFEN. A non-empty value is stored as-is.
func (s *Store) CreateGame(ctx context.Context, game *Game, startFEN string) error {
	if game == nil {
		return fmt.Errorf("coachstore: CreateGame requires a game")
	}

	ctx = s.Context(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		fillGameTimestamps(game, false)
		if game.Status == "" {
			game.Status = GameStatusActive
		}
		if game.ActiveBranchID == "" {
			game.ActiveBranchID = MainBranchID
		}

		if err := model.Create(ctx, game); err != nil {
			return err
		}

		fen := startFEN
		if fen == "" {
			fen = StandardStartFEN
		}

		return db.Table("game_branches").Insert(ctx, db.Values{
			"game_id":             game.ID,
			"id":                  MainBranchID,
			"parent_branch_id":    nil,
			"fork_ply":            0,
			"label":               MainBranchLabel,
			"start_fen":           fen,
			"root_moves_uci_json": "[]",
			"history_json":        "[]",
		})
	})
}

func (s *Store) loadGame(ctx context.Context, gameID string) (*LoadedGame, error) {
	ctx = s.Context(ctx)

	game, err := model.Find[Game](ctx, gameID)
	if err != nil {
		return nil, err
	}

	branches, err := model.Query[GameBranch]().
		WhereEq("game_id", gameID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	plans, err := model.Query[PlanBranch]().
		WhereEq("game_id", gameID).
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	chat, err := model.Query[ChatMessage]().
		WhereEq("game_id", gameID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return &LoadedGame{
		Game:     game,
		Branches: branches,
		Plans:    plans,
		Chat:     chat,
	}, nil
}

func fillGameTimestamps(game *Game, refreshUpdatedAt bool) {
	now := NowTimestamp()
	if game.CreatedAt == "" {
		game.CreatedAt = now
	}
	if game.UpdatedAt == "" {
		game.UpdatedAt = now
		return
	}
	// Keep a caller-supplied UpdatedAt that is already ahead of now so New Game
	// can stay LatestActiveGame when RFC3339 timestamps share the same second.
	if refreshUpdatedAt && game.UpdatedAt <= now {
		game.UpdatedAt = now
	}
}
