package coachstore

import (
	"context"
	"errors"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/vorticalbox/chess/internal/coachstore/migrations"
)

// CoachStore is the repository contract later phases inject. Open and
// OpenFromEnv are package constructors, not interface methods.
var _ CoachStore = (*Store)(nil)

type CoachStore interface {
	Close(ctx context.Context) error

	LatestActiveGame(ctx context.Context) (*LoadedGame, error)
	ListGames(ctx context.Context) ([]Game, error)
	LoadGame(ctx context.Context, gameID string) (*LoadedGame, error)
	SaveGame(ctx context.Context, game *Game) error
	CreateGame(ctx context.Context, game *Game, startFEN string) error

	UpsertGameBranch(ctx context.Context, branch *GameBranch) error
	ListGameBranches(ctx context.Context, gameID string) ([]GameBranch, error)
	DeleteGameBranch(ctx context.Context, gameID, branchID string) error

	SavePlanBranch(ctx context.Context, plan *PlanBranch) error
	ListPlanBranches(ctx context.Context, gameID string, branchID *string) ([]PlanBranch, error)
	DeletePlanBranchesAfterPly(ctx context.Context, gameID, branchID string, ply int64) error
	EnforceMaxPlansPerGame(ctx context.Context, gameID string, max int) error

	AppendChatMessage(ctx context.Context, msg *ChatMessage) error
	ListChatMessages(ctx context.Context, gameID string) ([]ChatMessage, error)
	GameHasPersistedCoachContent(ctx context.Context, gameID string) (bool, error)
	DeleteChatMessagesAfterPly(ctx context.Context, gameID, branchID string, ply int64) error
	DeleteChatMessageByID(ctx context.Context, id int64) error

	RecordCoachingMetric(ctx context.Context, metric *CoachingMetric) error
	ListCoachingMetrics(ctx context.Context, gameID string, kind *string) ([]CoachingMetric, error)
	DeleteCoachingMetricsAfterPly(ctx context.Context, gameID, branchID string, ply int64) error
	RecentCoachingMetrics(ctx context.Context, limit int) ([]CoachingMetric, error)
	CoachingMetricsForRecentGames(ctx context.Context, gameLimit int) ([]CoachingMetric, error)

	GetLessonProgress(ctx context.Context, lessonID string) (*LessonProgress, error)
	SaveLessonProgress(ctx context.Context, progress *LessonProgress) error
	ListLessonProgress(ctx context.Context) ([]LessonProgress, error)

	GetLearnerProfile(ctx context.Context) (*LearnerProfile, error)
	UpdateLearnerProfile(ctx context.Context, values db.Values) error
	LearnerProfileWithCounts(ctx context.Context) (*LearnerProfile, ProfileCounts, error)
}

// Store is the SQLite-backed CoachStore. It holds its own db.Open pool,
// separate from Laravel's DATABASE_URL connection.
type Store struct {
	conn   *db.DB
	memory bool

	mu     sync.Mutex
	closed bool
}

// Open resolves the database path, creates the parent directory when needed,
// opens a dedicated SQLite pool, and applies coach migrations. Callers own
// Close; Open does not register a process shutdown hook.
func Open(opts Options) (*Store, error) {
	path := ResolvePath(opts.Path, opts.BasePath)
	memory := path == MemoryPath

	if err := ensureParentDir(path); err != nil {
		return nil, err
	}

	// ResolvePath already joins BasePath. Leave Config.BasePath empty so the
	// SQLite driver does not join the same relative prefix a second time.
	cfg := db.Config{
		URL:  sqliteURL(path),
		Name: "coach",
	}
	if memory {
		cfg.MaxConnections = 1
	}

	conn, err := db.Open(cfg, sqlite.Driver)
	if err != nil {
		return nil, err
	}

	ctx := conn.Context(context.Background())
	if _, err := (db.Migrator{DB: conn, Migrations: migrations.All}).Migrate(ctx); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &Store{conn: conn, memory: memory}, nil
}

// OpenFromEnv opens the store at CHESS_COACH_DB, defaulting to DefaultDBPath
// relative to basePath.
func OpenFromEnv(env *config.Env, basePath string) (*Store, error) {
	return Open(Options{
		Path:     env.String("CHESS_COACH_DB", DefaultDBPath),
		BasePath: basePath,
	})
}

// Context returns a copy of ctx whose Laravel queries run on this store's
// connection pool.
func (s *Store) Context(ctx context.Context) context.Context {
	return s.conn.Context(ctx)
}

// Close checkpoints WAL on file databases, then closes the pool. A second
// Close is a no-op.
func (s *Store) Close(ctx context.Context) error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || s.conn == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var errs []error
	if !s.memory {
		if _, err := db.Exec(s.conn.Context(ctx), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
			errs = append(errs, err)
		}
	}
	if err := s.conn.Close(); err != nil {
		errs = append(errs, err)
	}
	s.closed = true

	return errors.Join(errs...)
}
