package main

// Golden contract suite. Cases: testdata/cases.json. Goldens: testdata/golden/.
// Regenerate goldens:   UPDATE_GOLDEN=1 go test ./cmd/zaid -run TestContract
// Run another binary:   ZAID_BIN=/path/to/zaid go test ./cmd/zaid -run TestContract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	root     = mustAbs("../..")
	fixtures = filepath.Join(root, "testdata", "fixtures")
	golden   = filepath.Join(root, "testdata", "golden")

	recordedHeaders = []string{"authorization", "content-type", "x-opencode-session"}
	sessionRE       = regexp.MustCompile(`^ses_[0-9a-f]{32}$`)
	caseIDRE        = regexp.MustCompile(`^/c/(\d+)/([^/?]+)`)
	htmlUnescaper   = strings.NewReplacer(`\u003c`, "<", `\u003e`, ">", `\u0026`, "&")
	// Status latencies vary per run; collapse them so goldens stay stable.
	jsonLatencyRE = regexp.MustCompile(`"(serverLatency|generationLatency)":-?[0-9]+(?:\.[0-9]+)?`)
	textLatencyRE = regexp.MustCompile(`(?m)([0-9]+(?:ms|s))(\)?)$`)

	defaultEnv = map[string]string{"ZAID_BASE_URL": "{{BASE}}/ok", "ZAID_MODEL": "test-model"}
	gitEnv     = []string{
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=zaid",
		"GIT_AUTHOR_EMAIL=zaid@example.test",
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=zaid",
		"GIT_COMMITTER_EMAIL=zaid@example.test",
		"GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	}
)

func mustAbs(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		panic(err)
	}
	return abs
}

type contractCase struct {
	Name    string             `json:"name"`
	Args    []string           `json:"args"`
	Env     map[string]*string `json:"env"`
	Stdin   string             `json:"stdin"`
	Repo    string             `json:"repo"`
	Config  string             `json:"config"`
	Files   map[string]string  `json:"files"`
	Lenient string             `json:"lenient"`
}

type recordedRequest struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers"`
	Body    json.RawMessage   `json:"body"`
}

type caseResult struct {
	ExitCode int               `json:"exitCode"`
	Stdout   string            `json:"stdout"`
	Stderr   string            `json:"stderr"`
	Requests []recordedRequest `json:"requests"`
}

// Binary under test: ZAID_BIN, or a fresh build of ./cmd/zaid.
var (
	binOnce sync.Once
	binPath string
	binDir  string
	binErr  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if binDir != "" {
		_ = os.RemoveAll(binDir)
	}
	os.Exit(code)
}

func zaidBin(t *testing.T) string {
	t.Helper()
	binOnce.Do(func() {
		if binPath = os.Getenv("ZAID_BIN"); binPath != "" {
			return
		}
		binDir, binErr = os.MkdirTemp("", "zaid-bin-")
		if binErr != nil {
			return
		}
		binPath = filepath.Join(binDir, "zaid")
		out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput()
		if err != nil {
			binErr = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	if binErr != nil {
		t.Fatal(binErr)
	}
	return binPath
}

// mockServer is an OpenAI-compatible server. URL shape: /c/<caseId>/<scenario>/<endpoint>.
type mockServer struct {
	*httptest.Server
	mu  sync.Mutex
	log map[string][]recordedRequest
}

func startServer(t *testing.T) *mockServer {
	t.Helper()
	m := &mockServer{log: map[string][]recordedRequest{}}
	m.Server = httptest.NewServer(http.HandlerFunc(m.handle))
	t.Cleanup(m.Close)
	return m
}

func (m *mockServer) handle(w http.ResponseWriter, r *http.Request) {
	match := caseIDRE.FindStringSubmatch(r.RequestURI)
	if match == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id, scenario := match[1], match[2]
	raw, _ := io.ReadAll(r.Body)

	body := json.RawMessage("null")
	if len(raw) > 0 {
		if json.Valid(raw) {
			// encoding/json escapes <, > and & on the wire; unescape so goldens
			// keep the literal characters.
			body = json.RawMessage(htmlUnescaper.Replace(string(raw)))
		} else {
			body, _ = json.Marshal(string(raw))
		}
	}
	headers := map[string]string{}
	for _, name := range recordedHeaders {
		if v, ok := r.Header[http.CanonicalHeaderKey(name)]; ok {
			headers[name] = strings.Join(v, ", ")
		}
	}

	m.mu.Lock()
	m.log[id] = append(m.log[id], recordedRequest{
		Method:  r.Method,
		Path:    r.RequestURI[len(match[0])-len(scenario)-1:],
		Headers: headers,
		Body:    body,
	})
	m.mu.Unlock()

	var parsed struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(raw, &parsed)
	respond(w, scenario, r.RequestURI, parsed.Stream)
}

func (m *mockServer) requests(id string) []recordedRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]recordedRequest{}, m.log[id]...)
}

func respond(w http.ResponseWriter, scenario, uri string, stream bool) {
	send := func(status int, typ string, data []byte) {
		w.Header().Set("Content-Type", typ)
		w.WriteHeader(status)
		_, _ = w.Write(data)
	}
	apiError := func(status int, message string) {
		data, _ := json.Marshal(map[string]map[string]string{"error": {"message": message, "type": "mock_error"}})
		send(status, "application/json", data)
	}

	switch scenario {
	case "unauthorized":
		apiError(http.StatusUnauthorized, "Invalid API key")
		return
	case "server-error":
		w.Header().Set("Retry-After-Ms", "1")
		apiError(http.StatusInternalServerError, "Upstream exploded")
		return
	case "not-found":
		send(http.StatusNotFound, "text/plain", []byte("nope"))
		return
	case "slow":
		time.Sleep(500 * time.Millisecond)
		respond(w, "ok", uri, stream)
		return
	case "no-models":
		if strings.HasSuffix(uri, "/models") {
			send(http.StatusNotFound, "text/plain", []byte("nope"))
			return
		}
	case "models-unauthorized":
		// /models is key-protected even though completions are not.
		if strings.HasSuffix(uri, "/models") {
			apiError(http.StatusUnauthorized, "Invalid API key")
			return
		}
	case "bad-models":
		// No /models endpoint: an HTML app shell answers instead.
		if strings.HasSuffix(uri, "/models") {
			send(http.StatusOK, "text/html; charset=utf-8", []byte("<!doctype html><title>app</title>"))
			return
		}
	case "chat-fails":
		if strings.HasSuffix(uri, "/chat/completions") {
			apiError(http.StatusNotFound, "model ghost does not exist")
			return
		}
	}

	switch {
	case strings.HasSuffix(uri, ".html"):
		send(http.StatusOK, "text/html; charset=utf-8", fixture("article.html"))
	case strings.HasSuffix(uri, "/models"):
		send(http.StatusOK, "application/json", fixture("models.json"))
	case strings.HasSuffix(uri, "/chat/completions") && !stream:
		name := "chat.json"
		if scenario == "rename" {
			name = "chat-rename.json"
		}
		send(http.StatusOK, "application/json", fixture(name))
	case strings.HasSuffix(uri, "/chat/completions"):
		name := "stream.sse"
		if scenario == "sse-edge" {
			name = "stream-edge.sse"
		}
		data := fixture(name)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		// Dribble the stream in small chunks so parsers must handle split lines.
		flusher := w.(http.Flusher)
		for len(data) > 0 {
			n := min(16, len(data))
			_, _ = w.Write(data[:n])
			flusher.Flush()
			data = data[n:]
		}
	default:
		send(http.StatusNotFound, "text/plain", []byte("unknown endpoint"))
	}
}

func fixture(name string) []byte {
	data, err := os.ReadFile(filepath.Join(fixtures, name))
	if err != nil {
		panic(err)
	}
	return data
}

func refusedOrigin(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	origin := "http://" + l.Addr().String()
	_ = l.Close()
	return origin
}

func setupRepo(t *testing.T, kind, cwd string) {
	t.Helper()
	env := append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + cwd}, gitEnv...)
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = cwd, env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	write := func(file, text string) {
		if err := os.WriteFile(filepath.Join(cwd, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	feature := func() {
		git("init", "-q", "-b", "main")
		write("a.txt", "alpha\n")
		git("add", "-A")
		git("commit", "-q", "-m", "base")
		git("checkout", "-q", "-b", "feature")
		write("a.txt", "alpha\nbeta\n")
		write("b.txt", "new file\n")
		git("add", "-A")
		git("commit", "-q", "-m", "change")
	}

	switch kind {
	case "empty":
		git("init", "-q", "-b", "main")
	case "unrelated":
		git("init", "-q", "-b", "base-branch")
		git("commit", "-q", "--allow-empty", "-m", "on branch a")
		git("checkout", "-q", "--orphan", "unrelated")
		git("commit", "-q", "--allow-empty", "-m", "on branch b")
	case "feature":
		feature()
	case "origin-head":
		feature()
		git("update-ref", "refs/remotes/origin/main", "main")
		git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	case "trunk-dirty":
		git("init", "-q", "-b", "trunk")
		write("a.txt", "alpha\n")
		git("add", "-A")
		git("commit", "-q", "-m", "base")
		write("a.txt", "alpha\ngamma\n")
	default:
		t.Fatalf("unknown repo setup: %s", kind)
	}
}

// runCase executes spec under id. Outputs are normalized so runs with
// different mock ids and temp dirs compare against one golden.
func runCase(t *testing.T, bin string, spec contractCase, id string, srv *mockServer, refused string) caseResult {
	t.Helper()
	cwd, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if spec.Repo != "" {
		setupRepo(t, spec.Repo, cwd)
	}

	// Files maps a name in the case directory to a fixture copied there.
	for name, fixtureName := range spec.Files {
		path := filepath.Join(cwd, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, fixture(fixtureName), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	base := srv.URL + "/c/" + id
	sub := strings.NewReplacer("{{BASE}}", base, "{{REFUSED}}", refused, "{{FIXTURES}}", fixtures).Replace
	norm := strings.NewReplacer(base, "{{BASE}}", refused, "{{REFUSED}}", strings.TrimPrefix(refused, "http://"), "{{REFUSED_ADDR}}",
		fixtures, "{{FIXTURES}}", cwd, "{{CWD}}").Replace

	// A case with config must not set repo: the config file would show up as an
	// untracked file in the git fixture. HOME is cwd, so the default path applies.
	if spec.Config != "" {
		path := filepath.Join(cwd, ".config", "zaid", "config.toml")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sub(spec.Config)), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// CI=1 disables the spinner so stderr is deterministic; spinner behaviour
	// has its own tests below.
	vars := map[string]string{}
	for k, v := range defaultEnv {
		vars[k] = sub(v)
	}
	for k, v := range spec.Env {
		if v == nil {
			delete(vars, k)
		} else {
			vars[k] = sub(*v)
		}
	}
	env := append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + cwd, "CI=1"}, gitEnv...)
	for k, v := range vars {
		env = append(env, k+"="+v)
	}

	args := make([]string, len(spec.Args))
	for i, a := range spec.Args {
		args[i] = sub(a)
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Dir, cmd.Env = cwd, env
	cmd.Stdin = strings.NewReader(sub(spec.Stdin))
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}

	requests := srv.requests(id)
	var sessions []string
	for i := range requests {
		r := &requests[i]
		r.Path = norm(r.Path)
		r.Body = json.RawMessage(norm(string(r.Body)))
		for k, v := range r.Headers {
			r.Headers[k] = norm(v)
		}
		session, ok := r.Headers["x-opencode-session"]
		if !ok || !sessionRE.MatchString(session) {
			continue
		}
		n := indexOf(sessions, session)
		if n < 0 {
			sessions = append(sessions, session)
			n = len(sessions) - 1
		}
		r.Headers["x-opencode-session"] = fmt.Sprintf("ses_<hex32 #%d>", n+1)
	}

	return caseResult{
		ExitCode: cmd.ProcessState.ExitCode(),
		Stdout:   normalizeLatency(norm(stdout.String())),
		Stderr:   norm(stderr.String()),
		Requests: requests,
	}
}

// normalizeLatency replaces measured durations with stable placeholders.
func normalizeLatency(s string) string {
	s = jsonLatencyRE.ReplaceAllString(s, `"$1":0`)
	return textLatencyRE.ReplaceAllString(s, "{{LATENCY}}${2}")
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

// toAny round-trips v through JSON so goldens and results compare structurally.
func toAny(t *testing.T, data []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func marshalIndent(t *testing.T, v any) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestContract(t *testing.T) {
	bin := zaidBin(t)
	srv := startServer(t)
	refused := refusedOrigin(t)
	update := os.Getenv("UPDATE_GOLDEN") == "1"

	var cases []contractCase
	if err := json.Unmarshal(fixtureFile(t, filepath.Join(root, "testdata", "cases.json")), &cases); err != nil {
		t.Fatal(err)
	}

	for i, spec := range cases {
		t.Run(spec.Name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(golden, spec.Name+".json")
			actual := marshalIndent(t, runCase(t, bin, spec, fmt.Sprint(i), srv, refused))

			if update {
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, actual, 0o644); err != nil {
					t.Fatal(err)
				}
			}

			expected := fixtureFile(t, file)
			got, want := toAny(t, actual).(map[string]any), toAny(t, expected).(map[string]any)
			if spec.Lenient != "" {
				if got["exitCode"] != want["exitCode"] {
					t.Errorf("exitCode = %v, want %v (%s)", got["exitCode"], want["exitCode"], spec.Lenient)
				}
				return
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("mismatch with %s\n--- got\n%s--- want\n%s", file, actual, expected)
			}
		})
	}
}

func fixtureFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with UPDATE_GOLDEN=1)", err)
	}
	return data
}

func spawnCollect(t *testing.T, bin string, args, env []string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	cmd.Stdin = strings.NewReader("")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func TestSpinnerWritesToStderrWhenPiped(t *testing.T) {
	bin := zaidBin(t)
	srv := startServer(t)
	env := []string{"PATH=" + os.Getenv("PATH"), "ZAID_BASE_URL=" + srv.URL + "/c/9001/slow", "ZAID_MODEL=test-model"}

	code, stdout, stderr := spawnCollect(t, bin, []string{"ask", "hello"}, env)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stderr, "Thinking...") {
		t.Errorf("stderr = %q, want spinner", stderr)
	}
	if want := "Mock reply: <b>bold</b> & \"quoted\" — नमस्ते\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestSpinnerSuppressedByCIAndJSON(t *testing.T) {
	bin := zaidBin(t)
	srv := startServer(t)
	base := []string{"PATH=" + os.Getenv("PATH"), "ZAID_BASE_URL=" + srv.URL + "/c/9002/slow", "ZAID_MODEL=test-model"}

	for _, tc := range []struct {
		env  []string
		args []string
	}{
		{append(append([]string{}, base...), "CI=1"), []string{"ask", "hello"}},
		{base, []string{"ask", "hello", "--json"}},
	} {
		code, _, stderr := spawnCollect(t, bin, tc.args, tc.env)
		if code != 0 || stderr != "" {
			t.Errorf("%v: exit %d stderr %q", tc.args, code, stderr)
		}
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// runInTty runs zaid under script(1) so stdout is a TTY; stderr goes to a file.
func runInTty(t *testing.T, args []string, scenario string) (int, string, string) {
	t.Helper()
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) not available")
	}
	bin := zaidBin(t)
	srv := startServer(t)
	errFile := filepath.Join(t.TempDir(), "stderr.txt")

	parts := []string{shellQuote(bin)}
	for _, a := range args {
		parts = append(parts, shellQuote(a))
	}
	inner := strings.Join(parts, " ") + " 2>" + shellQuote(errFile)
	scriptArgs := []string{"-qec", "sh -c " + shellQuote(inner), "/dev/null"}
	if runtime.GOOS == "darwin" {
		scriptArgs = []string{"-q", "/dev/null", "sh", "-c", inner}
	}
	env := []string{"PATH=" + os.Getenv("PATH"), "TERM=xterm-256color", "ZAID_BASE_URL=" + srv.URL + "/c/9003/" + scenario, "ZAID_MODEL=test-model"}

	var out bytes.Buffer
	cmd := exec.Command("script", scriptArgs...)
	cmd.Env = env
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	stderr, err := os.ReadFile(errFile)
	if err != nil {
		t.Fatal(err)
	}
	// macOS script echoes the EOF it reads from /dev/null as "^D" plus backspaces.
	stdout := strings.TrimLeft(strings.TrimPrefix(out.String(), "^D"), "\b")
	return cmd.ProcessState.ExitCode(), stdout, string(stderr)
}

func TestTTYEchoBeforeStreamedReply(t *testing.T) {
	code, stdout, stderr := runInTty(t, []string{"ask", "hello tty"}, "slow")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stdout, "\x1b[1m\x1b[36m") {
		t.Error("echo should be bold cyan")
	}
	echo, reply := strings.Index(stdout, "hello tty"), strings.Index(stdout, "Mock reply")
	if echo < 0 || reply < 0 || echo > reply {
		t.Errorf("echo must precede reply: %q", stdout)
	}
	if strings.Contains(stdout, "Thinking...") {
		t.Error("spinner must not reach stdout")
	}
	if !strings.Contains(stderr, "Thinking...") {
		t.Errorf("stderr = %q, want spinner", stderr)
	}
}

func TestTTYJSONSingleLine(t *testing.T) {
	code, stdout, stderr := runInTty(t, []string{"ask", "hello tty", "--json"}, "ok")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var lines []string
	for _, l := range regexp.MustCompile(`\r?\n`).Split(stdout, -1) {
		if l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("want 1 line, got %q", lines)
	}
	if strings.Contains(lines[0], "\x1b[") {
		t.Error("JSON must not contain color codes")
	}
	var payload struct {
		Input string `json:"input"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &payload); err != nil || payload.Input != "hello tty" {
		t.Errorf("payload %q: %v", lines[0], err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}
