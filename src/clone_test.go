package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type apiTransport struct {
	api  *url.URL
	next http.RoundTripper
}

func (t apiTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host == "api.github.com" {
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host, r.Host = t.api.Scheme, t.api.Host, ""
	}
	return t.next.RoundTrip(r)
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// Clones a repository that requires the token, runs again after a new commit,
// and also handles an empty repository.
func TestClonePrivateRepositoryTwice(t *testing.T) {
	raw := make([]byte, 20)
	rand.Read(raw)
	token := hex.EncodeToString(raw)

	remotes, source, work := t.TempDir(), t.TempDir(), t.TempDir()
	runGit(t, remotes, "init", "--bare", "-b", "main", "private.git")
	runGit(t, remotes, "init", "--bare", "-b", "main", "empty.git")
	runGit(t, source, "init", "-b", "main")
	commit := func(message string) string {
		runGit(t, source, "commit", "--allow-empty", "-m", message)
		runGit(t, source, "push", filepath.Join(remotes, "private.git"), "main")
		return runGit(t, source, "rev-parse", "HEAD")
	}
	head := commit("first")

	execPath := runGit(t, remotes, "--exec-path")
	backend := &cgi.Handler{
		Path: filepath.Join(execPath, "git-http-backend"),
		Env:  []string{"GIT_PROJECT_ROOT=" + remotes, "GIT_HTTP_EXPORT_ALL=1"},
	}
	gitServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, ok := r.BasicAuth(); !ok || user != "x-access-token" || pass != token {
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	defer gitServer.Close()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/empty/"):
			fmt.Fprint(w, `[]`)
		case strings.HasSuffix(r.URL.Path, "/branches"):
			fmt.Fprint(w, `[{"name":"main"}]`)
		default:
			fmt.Fprintf(w, `{"sha":%q,"commit":{"author":{"date":"2020-01-01T00:00:00Z"}}}`, head)
		}
	}))
	defer api.Close()
	apiURL, err := url.Parse(api.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = apiTransport{apiURL, original}
	defer func() { http.DefaultTransport = original }()

	// keep the developer's own Git credentials out of the test
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	if err := os.Mkdir(filepath.Join(work, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(work, "src"))

	clone := func(name string) {
		var wg sync.WaitGroup
		wg.Add(1)
		cloneAndPullRepo("octocat", Repository{Name: name, URL: gitServer.URL + "/" + name + ".git", Private: true}, token, &wg)
	}
	path := filepath.Join(work, "assets", "octocat", "private")

	clone("private")
	if got := runGit(t, path, "rev-parse", "HEAD"); got != head {
		t.Fatalf("first run: HEAD = %s, want %s", got, head)
	}
	head = commit("second")
	clone("private")
	if got := runGit(t, path, "rev-parse", "HEAD"); got != head {
		t.Fatalf("second run: HEAD = %s, want %s", got, head)
	}
	clone("empty")
	clone("empty")

	config, err := os.ReadFile(filepath.Join(path, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), token) || strings.Contains(string(config), "extraheader") {
		t.Error("credentials were written to the clone's config")
	}
}
