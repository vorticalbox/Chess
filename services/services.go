package services

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/shutdown"
)

// Services holds shared play dependencies constructed once at startup.
type Services struct {
	Analysis engine.AnalysisEngine
	Opponent engine.OpponentEngine
	Store    coachstore.CoachStore
	CoachLLM coachllm.CoachLLM
	Session  *coachsession.ChessCoachSession
}

// New wires the coach store, engines, LLM, and play session from the environment.
func New(env *config.Env, app *laravel.App) *Services {
	store, coachDBPath, err := openCoachStore(env, app)
	if err != nil {
		panic(fmt.Errorf("services: coach store: %w", err))
	}
	shutdown.Register(func(ctx context.Context) error {
		return store.Close(ctx)
	})

	testing := env.String("APP_ENV") == "testing"
	stockfishEnv := env.String("STOCKFISH")
	sfPath, sfErr := engine.FindStockfish(stockfishEnv)
	stockfishFound := sfErr == nil

	var (
		analysis engine.AnalysisEngine
		opponent engine.OpponentEngine
		llm      coachllm.CoachLLM
		llmAPI   string
	)

	if testing {
		analysis = engine.NewFakeAnalysisEngine()
		opponent = engine.NewFakeOpponentEngine()
		llm = coachllm.NewFakeCoachLLM()
		llmAPI = env.String("LLM_API", "ollama")
	} else {
		if !stockfishFound {
			panic(fmt.Errorf("services: stockfish: %w", sfErr))
		}
		analysisEngine, err := engine.NewStockfishAnalysisEngine(stockfishEnv)
		if err != nil {
			panic(fmt.Errorf("services: analysis engine: %w", err))
		}
		analysis = analysisEngine

		opponentEngine := engine.NewStockfishOpponentEngine(sfPath)
		opponent = opponentEngine

		llmCfg, err := coachllm.ConfigFromEnv(env)
		if err != nil {
			_ = analysisEngine.Close()
			_ = opponentEngine.Close()
			panic(fmt.Errorf("services: coach LLM config: %w", err))
		}
		llmClient, err := coachllm.New(llmCfg)
		if err != nil {
			_ = analysisEngine.Close()
			_ = opponentEngine.Close()
			panic(fmt.Errorf("services: coach LLM: %w", err))
		}
		llm = llmClient
		llmAPI = llmCfg.API
	}

	shutdown.Register(func(context.Context) error {
		return analysis.Close()
	})
	shutdown.Register(func(context.Context) error {
		return opponent.Close()
	})

	session, err := coachsession.NewChessCoachSession(analysis, opponent, store, llm)
	if err != nil {
		_ = analysis.Close()
		_ = opponent.Close()
		_ = store.Close(context.Background())
		panic(fmt.Errorf("services: play session: %w", err))
	}

	if !stockfishFound && sfErr != nil {
		sfPath = stockfishEnv
	}

	session.SetRuntimeInfo(coachsession.RuntimeInfo{
		StockfishPath:  sfPath,
		StockfishFound: stockfishFound,
		CoachDBPath:    coachDBPath,
		LLMAPI:         llmAPI,
	})

	return &Services{
		Analysis: analysis,
		Opponent: opponent,
		Store:    store,
		CoachLLM: llm,
		Session:  session,
	}
}

func openCoachStore(env *config.Env, app *laravel.App) (*coachstore.Store, string, error) {
	basePath := app.Config().App.BasePath
	coachPath := env.String("CHESS_COACH_DB", coachstore.DefaultDBPath)
	if env.String("APP_ENV") == "testing" && isDefaultCoachDB(coachPath, basePath) {
		coachPath = coachstore.MemoryPath
	}
	store, err := coachstore.Open(coachstore.Options{
		Path:     coachPath,
		BasePath: basePath,
	})
	return store, coachstore.ResolvePath(coachPath, basePath), err
}

func isDefaultCoachDB(path, basePath string) bool {
	if path == "" || path == coachstore.DefaultDBPath {
		return true
	}
	return coachstore.ResolvePath(path, basePath) == coachstore.ResolvePath(coachstore.DefaultDBPath, basePath)
}

// From returns application services from a request or job context.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
