package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/services"
	"github.com/vorticalbox/chess/tests"
)

var inertiaPageScript = regexp.MustCompile(`(?is)<script\s(?:[^>]*\s)?data-page(?:[\s=][^>]*)?>(.*?)</script>`)

func inertiaPlayStatus(t *testing.T, res *webtest.Response) coachsession.Status {
	t.Helper()
	match := inertiaPageScript.FindStringSubmatch(res.Body)
	if match == nil {
		t.Fatal("response is not an Inertia page")
	}
	var page struct {
		Props json.RawMessage `json:"props"`
	}
	if err := json.Unmarshal([]byte(match[1]), &page); err != nil {
		t.Fatalf("decode Inertia page JSON: %v", err)
	}
	var st coachsession.Status
	if err := json.Unmarshal(page.Props, &st); err != nil {
		t.Fatalf("decode play status props: %v", err)
	}
	return st
}

func sharedCoachDBEnv(t *testing.T) laraveltest.Option {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "coach.db")
	return laraveltest.Env(map[string]string{"CHESS_COACH_DB": dbPath})
}

func getStatus(t *testing.T, client *laraveltest.Client) coachsession.Status {
	t.Helper()
	return client.GetJSON("/api/status").AssertOK().JSON[coachsession.Status]()
}

func postJSON(t *testing.T, client *laraveltest.Client, path string, body map[string]any) *webtest.Response {
	t.Helper()
	return client.PostJSON(path, body)
}

func postMove(t *testing.T, client *laraveltest.Client, gen int64, uci string) coachsession.MoveResult {
	t.Helper()
	res := postJSON(t, client, "/api/move", map[string]any{
		"generation": gen,
		"uci":        uci,
	}).AssertOK()
	return res.JSON[coachsession.MoveResult]()
}

func postWithCSRF(t *testing.T, client *laraveltest.Client, path string, body map[string]any) *webtest.Response {
	t.Helper()
	warm := client.Get("/api/status").AssertOK()
	token := csrfTokenFromResponse(t, warm)
	return client.
		WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("X-CSRF-TOKEN", token).
		PostJSON(path, body)
}

func csrfTokenFromResponse(t *testing.T, res *webtest.Response) string {
	t.Helper()
	if c := res.Cookie("XSRF-TOKEN"); c != nil && c.Value != "" {
		decoded, err := url.PathUnescape(c.Value)
		if err != nil {
			t.Fatalf("decode XSRF-TOKEN: %v", err)
		}
		return decoded
	}
	t.Fatal("missing XSRF-TOKEN cookie after GET /api/status")
	return ""
}

func rehydrateSession(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	svc := services.From(client.Context())
	sess, err := coachsession.NewChessCoachSession(svc.Analysis, svc.Opponent, svc.Store, svc.CoachLLM)
	if err != nil {
		t.Fatalf("rehydrate session: %v", err)
	}
	svc.Session = sess
}

func swapScriptedOpponent(t *testing.T, client *laraveltest.Client, script ...string) {
	t.Helper()
	svc := services.From(client.Context())
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), script...)
	svc.Opponent = opp
	sess, err := coachsession.NewChessCoachSession(svc.Analysis, opp, svc.Store, svc.CoachLLM)
	if err != nil {
		t.Fatalf("session with scripted opponent: %v", err)
	}
	svc.Session = sess
}

func swapCoachLLM(t *testing.T, client *laraveltest.Client, llm coachllm.CoachLLM) {
	t.Helper()
	svc := services.From(client.Context())
	svc.CoachLLM = llm
	sess, err := coachsession.NewChessCoachSession(svc.Analysis, svc.Opponent, svc.Store, llm)
	if err != nil {
		t.Fatalf("session with custom llm: %v", err)
	}
	svc.Session = sess
}

// c6Qxe5BestAnalysis forces Qxe5 as the top engine line on the c6 test position.
type c6Qxe5BestAnalysis struct {
	engine.AnalysisEngine
}

func (a *c6Qxe5BestAnalysis) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]engine.EngineLine, error) {
	if pos != nil && strings.Contains(pos.FEN(), "2Q1P3/2P5") {
		if k <= 0 {
			k = 1
		}
		return []engine.EngineLine{{
			PV:  []string{"d8e5"},
			SAN: []string{"Qxe5"},
		}}, nil
	}
	return a.AnalysisEngine.TopMoves(ctx, pos, k, nodes)
}

func swapAnalysisEngine(t *testing.T, client *laraveltest.Client, analysis engine.AnalysisEngine) {
	t.Helper()
	svc := services.From(client.Context())
	svc.Analysis = analysis
	sess, err := coachsession.NewChessCoachSession(analysis, svc.Opponent, svc.Store, svc.CoachLLM)
	if err != nil {
		t.Fatalf("session with custom analysis: %v", err)
	}
	svc.Session = sess
}

func seedMainlineHistory(t *testing.T, client *laraveltest.Client, startFEN string, history []string) {
	t.Helper()
	svc := services.From(client.Context())
	ctx := client.Context()
	st := getStatus(t, client)
	historyJSON, err := json.Marshal(history)
	if err != nil {
		t.Fatalf("marshal history: %v", err)
	}
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	loaded, err := svc.Store.LoadGame(ctx, st.Game.ID)
	if err != nil {
		t.Fatalf("load game: %v", err)
	}
	for i := range loaded.Branches {
		if loaded.Branches[i].ID == coachstore.MainBranchID {
			loaded.Branches[i].StartFEN = startFEN
			loaded.Branches[i].HistoryJSON = string(historyJSON)
			if err := svc.Store.UpsertGameBranch(ctx, &loaded.Branches[i]); err != nil {
				t.Fatalf("upsert branch: %v", err)
			}
			break
		}
	}
	loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := svc.Store.SaveGame(ctx, &loaded.Game); err != nil {
		t.Fatalf("save game: %v", err)
	}
	rehydrateSession(t, client)
}

func assertHistoryMaterial(t *testing.T, st coachsession.Status) {
	t.Helper()
	wantFrames := len(st.History)
	if wantFrames == 0 {
		t.Fatal("expected at least one history frame")
	}
	for _, frame := range st.History {
		mat, err := engine.MaterialSnapshot(frame.FEN)
		if err != nil {
			t.Fatalf("material snapshot ply %d: %v", frame.Ply, err)
		}
		if len(frame.Material.WhiteCaptured) != len(mat.WhiteCaptured) ||
			len(frame.Material.BlackCaptured) != len(mat.BlackCaptured) ||
			frame.Material.WhiteMaterial != mat.WhiteMaterial ||
			frame.Material.BlackMaterial != mat.BlackMaterial ||
			frame.Material.MaterialDelta != mat.WhiteDelta {
			t.Fatalf("ply %d material mismatch: got %+v want white_cap=%v black_cap=%v wmat=%d bmat=%d delta=%d",
				frame.Ply, frame.Material, mat.WhiteCaptured, mat.BlackCaptured, mat.WhiteMaterial, mat.BlackMaterial, mat.WhiteDelta)
		}
	}
}

func assertPlaySnapshotFields(t *testing.T, st coachsession.Status) {
	t.Helper()
	if st.FEN == "" || st.Generation < 1 {
		t.Fatalf("missing fen/generation: %+v", st)
	}
	if st.LegalMoves == nil {
		t.Fatal("legal_moves is nil")
	}
	if st.Game.ID == "" || st.Game.LevelKey == "" || st.Game.CreatedAt == "" || st.Game.UpdatedAt == "" || st.Game.ActiveBranchID == "" {
		t.Fatalf("missing game metadata: %+v", st.Game)
	}
	if st.CoachDBPath == "" || strings.Contains(st.CoachDBPath, ".chess-coach/coach.db") {
		t.Fatalf("unexpected coach_db_path %q", st.CoachDBPath)
	}
	if st.Model == "" || st.LLMAPI == "" {
		t.Fatalf("missing runtime model/llm_api: model=%q llm=%q", st.Model, st.LLMAPI)
	}
	if st.StockfishPath == "" && st.StockfishFound {
		t.Fatal("stockfish_found without stockfish_path")
	}
	if st.CoachingCards == nil {
		t.Fatal("coaching_cards should be non-nil slice")
	}
	assertHistoryMaterial(t, st)
}

func assertCompletedTermination(t *testing.T, st coachsession.Status, term string) {
	t.Helper()
	if st.Status != coachstore.GameStatusCompleted {
		t.Fatalf("status = %q, want completed", st.Status)
	}
	if st.Termination == nil || *st.Termination != term {
		t.Fatalf("termination = %v, want %q", st.Termination, term)
	}
}

func postMoveExpectStatus(t *testing.T, client *laraveltest.Client, gen int64, uci string, status int) {
	t.Helper()
	postJSON(t, client, "/api/move", map[string]any{
		"generation": gen,
		"uci":        uci,
	}).AssertStatus(status)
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

func installRecordingOpponent(t *testing.T, client *laraveltest.Client) *recordingOpponent {
	t.Helper()
	svc := services.From(client.Context())
	rec := newRecordingOpponent(engine.NewFakeOpponentEngine())
	svc.Opponent = rec
	sess, err := coachsession.NewChessCoachSession(svc.Analysis, rec, svc.Store, svc.CoachLLM)
	if err != nil {
		t.Fatalf("recording session: %v", err)
	}
	svc.Session = sess
	return rec
}

func newPlayClient(t *testing.T, opts ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return tests.New(t, opts...)
}

func assertForbiddenCSRF(t *testing.T, res *webtest.Response) {
	t.Helper()
	res.AssertForbidden()
	if got := res.Header.Get("X-Csrf-Error"); got != "token-mismatch" && !strings.EqualFold(got, "token-mismatch") {
		if got2 := res.Header.Get("X-CSRF-Error"); got2 != "token-mismatch" {
			t.Fatalf("CSRF header = %q, want token-mismatch", got)
		}
	}
}

func postDraw(t *testing.T, client *laraveltest.Client, gen int64) coachsession.DrawResult {
	t.Helper()
	res := postJSON(t, client, "/api/draw", map[string]any{"generation": gen}).AssertOK()
	return res.JSON[coachsession.DrawResult]()
}

func quietTwentyPlies(t *testing.T) []string {
	t.Helper()
	g := chess.NewGame()
	moves := make([]string, 0, 20)
	for len(moves) < 20 {
		legal := g.LegalMoves()
		if len(legal) == 0 {
			t.Fatalf("ran out of legal moves at %d plies", len(moves))
		}
		var chosen chess.Move
		for _, m := range legal {
			u, err := chess.UCI().Encode(g.Position(), m)
			if err != nil {
				continue
			}
			if u == "a2a3" || u == "a7a6" || u == "h2h3" || u == "h7h6" {
				chosen = m
				break
			}
		}
		if chosen == (chess.Move{}) {
			chosen = legal[0]
		}
		u, err := chess.UCI().Encode(g.Position(), chosen)
		if err != nil {
			t.Fatalf("encode move: %v", err)
		}
		if _, err := g.Move(chosen, nil); err != nil {
			t.Fatalf("apply %s: %v", u, err)
		}
		moves = append(moves, u)
	}
	return moves
}

func bootSecondClient(t *testing.T, first *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	st, err := services.From(first.Context()).Session.Status(first.Context())
	if err != nil {
		t.Fatalf("status from first client: %v", err)
	}
	if st.CoachDBPath == coachstore.MemoryPath {
		t.Fatal("resume test needs a file-backed CHESS_COACH_DB")
	}
	return tests.New(t, laraveltest.Env(map[string]string{"CHESS_COACH_DB": st.CoachDBPath}))
}

func assertHTTPConflictCompleted(t *testing.T, client *laraveltest.Client, gen int64) {
	t.Helper()
	postMoveExpectStatus(t, client, gen, "e2e4", http.StatusConflict)
}
