package commands

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestImageStem(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"golden-gate-sunset", "golden-gate-sunset", true},
		{"`Golden Gate Sunset.png`", "golden-gate-sunset", true},
		{`"photo_2024"`, "photo-2024", true},
		{"  lighthouse--at--night .jpeg\n", "lighthouse-at-night", true},
		{"hello!!", "", false},
		{"photo.jpg.png", "", false},
		{"", "", false},
		{"-leading-and-trailing-", "leading-and-trailing", true},
	}
	for _, tc := range cases {
		got, ok := imageStem(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("imageStem(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRenameToFreeNameKeepsExistingFiles(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(src, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	taken := filepath.Join(dir, "golden-gate-sunset.png")
	if err := os.WriteFile(taken, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	target, err := renameToFreeName(src, "golden-gate-sunset", ".png")
	if err != nil {
		t.Fatalf("renameToFreeName() error = %v", err)
	}

	want := filepath.Join(dir, "golden-gate-sunset-2.png")
	if target != want {
		t.Errorf("target = %q, want %q", target, want)
	}
	if data, err := os.ReadFile(taken); err != nil || string(data) != "old" {
		t.Errorf("existing target = %q, %v; want it untouched", data, err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("source still exists: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "new" {
		t.Errorf("renamed file = %q, %v; want contents of source", data, err)
	}
}

func TestFreeNameSkipsExistingTargets(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(src, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"golden-gate-sunset.png", "golden-gate-sunset-2.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	target, err := freeName(src, "golden-gate-sunset", ".png")
	if err != nil {
		t.Fatalf("freeName() error = %v", err)
	}
	want := filepath.Join(dir, "golden-gate-sunset-3.png")
	if target != want {
		t.Errorf("target = %q, want %q", target, want)
	}
	if _, err := os.Stat(src); err != nil {
		t.Errorf("freeName moved the source: %v", err)
	}
}

func TestRenameImageDryRunDoesNotMove(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"golden-gate-sunset"}}]}`)
	}))
	defer srv.Close()
	t.Setenv("ZAID_BASE_URL", srv.URL)
	t.Setenv("ZAID_MODEL", "test-model")

	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(src, []byte("\x89PNG\r\n\x1a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := run(t, "rename-image", src, "--json", "--dry-run")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}

	var payload struct {
		Target  string `json:"target"`
		Renamed bool   `json:"renamed"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode %q: %v", out, err)
	}
	want := filepath.Join(dir, "golden-gate-sunset.png")
	if payload.Target != want {
		t.Errorf("target = %q, want %q", payload.Target, want)
	}
	if payload.Renamed {
		t.Error("renamed = true during dry run")
	}
	if _, err := os.Stat(src); err != nil {
		t.Errorf("dry run moved the source: %v", err)
	}
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Errorf("dry run created the target: %v", err)
	}
}

func TestRenameToFreeNameNoopWhenStemMatches(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(src, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	target, err := renameToFreeName(src, "photo", ".png")
	if err != nil || target != src {
		t.Errorf("renameToFreeName() = %q, %v; want %q, nil", target, err, src)
	}
}
