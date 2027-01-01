package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

type redirectTransport struct {
	target *url.URL
	next   http.RoundTripper
}

func (t redirectTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host, r.Host = t.target.Scheme, t.target.Host, ""
	return t.next.RoundTrip(r)
}

// fakeGitHub serves handler in place of api.github.com.
func fakeGitHub(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target, original}
	t.Cleanup(func() {
		http.DefaultTransport = original
		server.Close()
	})
}

// writePage returns items two at a time with a GitHub style Link header.
func writePage(w http.ResponseWriter, r *http.Request, items []any) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(page, 1)
	start := min((page-1)*2, len(items))
	end := min(start+2, len(items))
	if end < len(items) {
		q := r.URL.Query()
		q.Set("page", strconv.Itoa(page+1))
		w.Header().Set("Link", fmt.Sprintf(`<https://api.github.com%s?%s>; rel="next", <https://api.github.com%s?page=9>; rel="last"`,
			r.URL.Path, q.Encode(), r.URL.Path))
	}
	json.NewEncoder(w).Encode(items[start:end])
}

func TestListsEveryRepository(t *testing.T) {
	repos := []any{}
	for i := range 5 {
		repos = append(repos, Repository{Name: fmt.Sprintf("repo%d", i)})
	}

	tests := []struct {
		name, mode, pseudo, token, path, query string
	}{
		{"user without token", "users", "octocat", "", "/users/octocat/repos", "type=owner"},
		{"organisation without token", "orgs", "acme", "", "/orgs/acme/repos", "type=all"},
		{"organisation with token", "orgs", "acme", "t0ken", "/orgs/acme/repos", "type=all"},
		{"own account", "users", "OctoCat", "t0ken", "/user/repos", "affiliation=owner"},
		{"another user", "users", "someone", "t0ken", "/users/someone/repos", "type=owner"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pages := 0
			fakeGitHub(t, func(w http.ResponseWriter, r *http.Request) {
				auth, sent := r.Header["Authorization"]
				if tc.token == "" && sent || tc.token != "" && (!sent || auth[0] != "Bearer "+tc.token) {
					w.WriteHeader(http.StatusUnauthorized)
					t.Errorf("unexpected Authorization header on %s", r.URL.Path)
					return
				}
				switch {
				case r.URL.Path == "/user":
					fmt.Fprint(w, `{"login":"octocat"}`)
				case r.URL.Path == tc.path && strings.Contains(r.URL.RawQuery, tc.query):
					pages++
					writePage(w, r, repos)
				default:
					t.Errorf("unexpected request %s", r.URL)
					fmt.Fprint(w, `[]`)
				}
			})

			got := getRepositories(setURL(tc.mode, tc.pseudo, tc.token), tc.token)
			if len(got) != 5 || pages != 3 {
				t.Errorf("got %d repositories from %d pages, want 5 from 3", len(got), pages)
			}
		})
	}
}

func TestMostRecentCommitReadsEveryBranchPage(t *testing.T) {
	branches := []any{Branch{"a"}, Branch{"b"}, Branch{"c"}}
	fakeGitHub(t, func(w http.ResponseWriter, r *http.Request) {
		if _, sent := r.Header["Authorization"]; sent {
			t.Errorf("Authorization header sent without a token on %s", r.URL.Path)
		}
		if strings.HasSuffix(r.URL.Path, "/branches") {
			writePage(w, r, branches)
			return
		}
		sha := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		day := map[string]int{"a": 1, "b": 2, "c": 3}[sha]
		fmt.Fprintf(w, `{"sha":%q,"commit":{"author":{"date":"2020-01-0%dT00:00:00Z"}}}`, sha, day)
	})

	if got := getMostRecentCommit("octocat", "repo", ""); got.SHA != "c" {
		t.Errorf("most recent commit = %q, want the one on the second page (c)", got.SHA)
	}
}
