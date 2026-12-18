package gitapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProjectPath(t *testing.T) {
	gh := Config{Type: GitHub, BaseURL: "https://api.github.com"}
	for _, remote := range []string{"git@github.com:org/a.b.git", "ssh://git@github.com:22/org/a.b.git"} {
		if path, err := gh.ProjectPath(remote); err != nil || path != "org/a.b" {
			t.Fatalf("%s: %q %v", remote, path, err)
		}
	}
	for _, remote := range []string{"git@github.com:foo", "git@github.com:foo/bar/baz", "git@github.com:foo/..", "git@github.com.fake:org/repo", "https://github.com/foo/bar"} {
		if gh.ValidateProject(remote, nil) == nil {
			t.Errorf("accepted %q", remote)
		}
	}
	gl := Config{Type: GitLab, BaseURL: "https://gitlab.example.com/api/v4"}
	if gl.ValidateProject("git@gitlab.example.com:org/repo", nil) == nil {
		t.Error("GitLab project ID required")
	}
	if g, err := newGitHub(Config{Type: GitHub, BaseURL: "https://github.com", Token: "test"}); err != nil || g.base != "https://api.github.com" {
		t.Fatalf("wrong API endpoint: %v", err)
	}
}

func TestGitHubRepository(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" || r.Method != "GET" {
			t.Error("unexpected request")
		}
		switch r.URL.EscapedPath() {
		case "/api/v3/user":
			fmt.Fprint(w, `{"login":"test"}`)
		case "/api/v3/repos/org/app":
			fmt.Fprint(w, `{"default_branch":"trunk"}`)
		case "/api/v3/repos/org/app/branches":
			fmt.Fprint(w, `[{"name":"trunk"}]`)
		case "/api/v3/repos/org/private":
			fmt.Fprint(w, `{"default_branch":"main"}`)
		case "/api/v3/repos/org/app/branches/feature%2Ftest":
			fmt.Fprint(w, `{"commit":{"sha":"abcd"}}`)
		case "/api/v3/repos/org/app/compare/trunk...abcd":
			fmt.Fprint(w, `{"status":"ahead"}`)
		case "/api/v3/repos/org/app/compare/trunk...old":
			fmt.Fprint(w, `{"status":"diverged"}`)
		case "/api/v3/repos/org/app/tags":
			if r.URL.Query().Get("page") == "1" {
				w.Header().Set("Link", `<https://example.com/next>; rel="next"`)
				fmt.Fprint(w, `[{"name":"v1","commit":{"sha":"old"}},{"name":"other","commit":{"sha":"abcd"}}]`)
			} else {
				fmt.Fprint(w, `[{"name":"v2","commit":{"sha":"abcd"}}]`)
			}
		case "/api/v3/repos/org/app/contents/app%20foo/version.json":
			if r.URL.Query().Get("ref") != "abcd" || r.Header.Get("Accept") != "application/vnd.github.raw+json" {
				t.Error("wrong file request")
			}
			fmt.Fprint(w, `{"needBuild":true}`)
		case "/api/v3/repos/org/app/branches/forbidden":
			w.WriteHeader(403)
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	cfg := Config{Type: GitHub, BaseURL: server.URL, Token: "test"}
	if err := TestGitHubConnection(cfg); err != nil {
		t.Fatal(err)
	}
	repo, err := cfg.Open("git@127.0.0.1:org/app.git", nil)
	if err != nil {
		t.Fatal(err)
	}
	head, err := repo.BranchHead("feature/test")
	if err != nil || head != "abcd" {
		t.Fatalf("branch: %s %v", head, err)
	}
	if h, err := repo.BranchHead("missing"); err != nil || h != "" {
		t.Fatalf("missing branch: %s %v", h, err)
	}
	if _, err := repo.BranchHead("forbidden"); err == nil {
		t.Error("403 must fail")
	}
	private, err := cfg.Open("git@127.0.0.1:org/private.git", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := private.BranchHead("missing"); err == nil {
		t.Error("inaccessible repository should not be skipped")
	}
	for sha, want := range map[string]bool{"abcd": true, "old": false} {
		if ok, err := repo.ContainsBase("feature/test", sha); err != nil || ok != want {
			t.Fatalf("comparison: %v %v", ok, err)
		}
	}
	if tag, err := repo.BuildTag("feature/test", head, "v"); err != nil || tag != "v2" {
		t.Fatalf("tag: %q %v", tag, err)
	}
	if data, err := repo.File("app foo/version.json", head); err != nil || string(data) != `{"needBuild":true}` {
		t.Fatalf("file: %q %v", data, err)
	}
	if data, err := repo.File("missing", head); err != nil || data != nil {
		t.Error("missing file", err)
	}
}

func TestGitLabRepository(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("PRIVATE-TOKEN") != "test" {
			t.Error("missing GitLab token")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v4/projects/42/repository/branches/main":
			fmt.Fprint(w, `{"name":"main","commit":{"id":"abc"}}`)
		case "/api/v4/projects/42/repository/tags":
			if r.URL.Query().Get("search") != "^main" {
				t.Error("tag prefix lost")
			}
			fmt.Fprint(w, `[{"name":"main.3","commit":{"id":"abc"}}]`)
		case "/api/v4/projects/42/repository/files/pkg/version.json/raw":
			fmt.Fprint(w, `{"version":"main.3"}`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	id := 42
	cfg := Config{Type: GitLab, BaseURL: server.URL, Token: "test"}
	repo, err := cfg.Open("git@127.0.0.1:group/sub/app.git", &id)
	if err != nil {
		t.Fatal(err)
	}
	head, err := repo.BranchHead("main")
	if head != "abc" || err != nil {
		t.Fatalf("head %q %v", head, err)
	}
	if tag, err := repo.BuildTag("main", head, "main"); err != nil || tag != "main.3" {
		t.Fatalf("tag %q %v", tag, err)
	}
	if data, err := repo.File("pkg/version.json", head); err != nil || string(data) != `{"version":"main.3"}` {
		t.Fatalf("file: %q %v", data, err)
	}
}
