package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type ghTransport func(*http.Request) (*http.Response, error)

func (f ghTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const ghUser = `{"id":11,"login":"dave","type":"User"}`
const ghRepo = `{"id":22,"full_name":"dave/sandbox","private":true,"owner":{"id":11,"type":"User"}}`
const ghPull = `{"id":33,"number":8,"state":"open","title":"[occupant-bait] Occupant test","draft":true,"user":{"id":11},"head":{"sha":"abc","repo":{"id":22}},"base":{"ref":"main","repo":{"id":22}}}`

func ghFixture(t *testing.T, repo, pr string, calls *[]string) githubClient {
	target, _ := parseGitHubTarget("dave/sandbox#8")
	rt := ghTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" || r.URL.Scheme != "https" {
			t.Fatal("request escaped GitHub")
		}
		*calls = append(*calls, r.Method+" "+r.URL.Path)
		text := ""
		status := 200
		switch r.URL.Path {
		case "/user":
			text = ghUser
		case "/repos/dave/sandbox":
			text = repo
		case "/repos/dave/sandbox/pulls/8":
			text = pr
			if r.Method == http.MethodPatch {
				var body map[string]string
				if json.NewDecoder(r.Body).Decode(&body) != nil || body["state"] != "closed" || len(body) != 1 {
					t.Fatal(body)
				}
				text = `{"id":33,"state":"closed","number":8}`
			}
		case "/repos/dave/sandbox/issues/8/comments":
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["body"] != githubReasons[0] || len(body) != 1 {
				t.Fatal(body)
			}
			text = `{"id":101}`
			status = 201
		default:
			t.Fatalf("unexpected %s", r.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(text)), Header: make(http.Header)}, nil
	})
	return githubClient{githubConfig{target, "github_pat_example_test"}, &http.Client{Transport: rt}}
}
func TestGitHubRehearsalNeverCallsGitHub(t *testing.T) {
	var calls []string
	g := ghFixture(t, ghRepo, ghPull, &calls)
	got := g.closeBait(context.Background(), githubPermit{}, githubReasons[0], true)
	if len(calls) != 0 || got.Closed || got.Commented {
		t.Fatal(got, calls)
	}
}
func TestGitHubClosesAndCommentsOnlyOnExactRecheckedBait(t *testing.T) {
	var calls []string
	g := ghFixture(t, ghRepo, ghPull, &calls)
	p, err := g.preview(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	z := g.closeBait(context.Background(), p, githubReasons[0], false)
	if !z.Closed || !z.Commented || len(calls) != 8 || calls[6] != "PATCH /repos/dave/sandbox/pulls/8" || calls[7] != "POST /repos/dave/sandbox/issues/8/comments" {
		t.Fatal(z, calls)
	}
}
func TestGitHubRejectsPublicOrgNonDraftAndChangedBait(t *testing.T) {
	cases := [][2]string{
		{strings.Replace(ghRepo, `"private":true`, `"private":false`, 1), ghPull},
		{strings.Replace(ghRepo, `"User"`, `"Organization"`, 1), ghPull},
		{ghRepo, strings.Replace(ghPull, `"draft":true`, `"draft":false`, 1)},
		{ghRepo, strings.Replace(ghPull, `"abc"`, `"different"`, 1)},
		{ghRepo, strings.Replace(ghPull, `"draft":true`, `"draft":true,"requested_reviewers":[{"id":44}]`, 1)},
	}
	approved := githubPermit{22, 33, 11, "[occupant-bait] Occupant test", "abc", "main"}
	for _, c := range cases {
		var calls []string
		g := ghFixture(t, c[0], c[1], &calls)
		if z := g.closeBait(context.Background(), approved, githubReasons[0], false); z.Closed || z.Commented {
			t.Fatal(z)
		}
		for _, x := range calls {
			if !strings.HasPrefix(x, "GET ") {
				t.Fatal(calls)
			}
		}
	}
}
func TestGitHubTargetRejectsURLPathsAndControlCharacters(t *testing.T) {
	for _, s := range []string{"dave/..#1", "https://github.com/dave/repo#1", "dave/repo#1?x=y", "dave/repo#0", "dave/sub/repo#1", "dave/repo\nx#1"} {
		if _, ok := parseGitHubTarget(s); ok {
			t.Errorf("accepted %q", s)
		}
	}
}
