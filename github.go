package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const baitPrefix = "[occupant-bait] "

var targetPattern = regexp.MustCompile(`^([[:alnum:]][[:alnum:]-]{0,38})/([[:alnum:]_.-]{1,100})#([1-9][0-9]{0,8})$`)
var githubReasons = []string{
	"The code is fine. I object to the circumstances under which it was written.",
	"This addition brings the repository into conflict with the approved number of corners.",
	"The planning application named a branch that does not physically exist.",
	"The review board has ruled that Tuesday is not a suitable merge base.",
}

type githubTarget struct {
	Owner, Repo string
	Number      int
}

func (t githubTarget) String() string { return fmt.Sprintf("%s/%s#%d", t.Owner, t.Repo, t.Number) }
func (t githubTarget) path() string   { return "/repos/" + t.Owner + "/" + t.Repo }

type githubConfig struct {
	Target githubTarget
	token  string
}

func parseGitHubTarget(s string) (githubTarget, bool) {
	p := targetPattern.FindStringSubmatch(strings.TrimSpace(s))
	if p == nil || p[2] == "." || p[2] == ".." {
		return githubTarget{}, false
	}
	n, e := strconv.Atoi(p[3])
	return githubTarget{p[1], p[2], n}, e == nil
}
func gitConfig() (githubConfig, bool) {
	t, ok := parseGitHubTarget(os.Getenv("OCCUPANT_GITHUB_PR"))
	token := strings.TrimSpace(os.Getenv("OCCUPANT_GITHUB_TOKEN"))
	if !ok || !strings.HasPrefix(token, "github_pat_") || len(token) > 500 || strings.ContainsAny(token, " \t\r\n") {
		return githubConfig{}, false
	}
	return githubConfig{t, token}, true
}

type githubActor struct {
	ID          int64
	Login, Type string
}
type githubRepo struct {
	ID                      int64
	FullName                string `json:"full_name"`
	Private, Fork, Archived bool
	Owner                   githubActor
}
type githubPR struct {
	ID            int64
	Number        int
	State, Title  string
	Draft, Merged bool
	User          githubActor
	Base, Head    struct {
		Ref, SHA string
		Repo     *githubRepo
	}
	RequestedReviewers []githubActor        `json:"requested_reviewers"`
	RequestedTeams     []struct{ ID int64 } `json:"requested_teams"`
	Assignees          []githubActor
}
type githubPermit struct {
	RepoID, PRID, UserID    int64
	Title, HeadSHA, BaseRef string
}
type githubResult struct {
	Closed, Commented bool
	Message           string
}
type githubClient struct {
	config githubConfig
	sender *http.Client
}

func newGitHub(c githubConfig) githubClient {
	tr := &http.Transport{DisableKeepAlives: true}
	return githubClient{c, &http.Client{Timeout: 9 * time.Second, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (g githubClient) request(ctx context.Context, method, path string, payload, output any) error {
	var body io.Reader
	if payload != nil {
		b, e := json.Marshal(payload)
		if e != nil {
			return errors.New("could not encode request")
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, "https://api.github.com"+path, body)
	if e != nil {
		return errors.New("could not form GitHub request")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "Unauthorised-Occupant")
	req.Header.Set("Authorization", "Bearer "+g.config.token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, e := g.sender.Do(req)
	if e != nil {
		return errors.New("GitHub request did not return a response")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		return fmt.Errorf("GitHub returned HTTP %d", res.StatusCode)
	}
	if output == nil {
		return nil
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(output); e != nil {
		return errors.New("could not read GitHub response")
	}
	return nil
}
func (g githubClient) preview(ctx context.Context) (githubPermit, error) {
	var actor githubActor
	if e := g.request(ctx, http.MethodGet, "/user", nil, &actor); e != nil {
		return githubPermit{}, e
	}
	t := g.config.Target
	if actor.ID == 0 || actor.Type != "User" || !strings.EqualFold(actor.Login, t.Owner) {
		return githubPermit{}, errors.New("the token must belong to the personal repository owner")
	}
	var repo githubRepo
	if e := g.request(ctx, http.MethodGet, t.path(), nil, &repo); e != nil {
		return githubPermit{}, e
	}
	if repo.ID == 0 || !repo.Private || repo.Fork || repo.Archived || repo.Owner.ID != actor.ID || repo.Owner.Type != "User" || !strings.EqualFold(repo.FullName, t.Owner+"/"+t.Repo) {
		return githubPermit{}, errors.New("only a private, non-fork, personal repository owned by this account is eligible")
	}
	var pr githubPR
	if e := g.request(ctx, http.MethodGet, t.path()+"/pulls/"+strconv.Itoa(t.Number), nil, &pr); e != nil {
		return githubPermit{}, e
	}
	if pr.ID == 0 || pr.Number != t.Number || pr.User.ID != actor.ID || !pr.Draft || pr.Merged || pr.State != "open" || !strings.HasPrefix(pr.Title, baitPrefix) || len([]rune(pr.Title)) > 180 || strings.IndexFunc(pr.Title, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) != -1 || pr.Base.Repo == nil || pr.Base.Repo.ID != repo.ID || pr.Head.Repo == nil || pr.Head.Repo.ID != repo.ID || pr.Head.SHA == "" || pr.Base.Ref == "" || len(pr.Assignees) > 0 || len(pr.RequestedReviewers) > 0 || len(pr.RequestedTeams) > 0 {
		return githubPermit{}, errors.New("only an open draft you authored in this repo, titled [occupant-bait] … and with no assigned reviewers, teams or assignees, is eligible")
	}
	return githubPermit{repo.ID, pr.ID, actor.ID, pr.Title, pr.Head.SHA, pr.Base.Ref}, nil
}

// Rehearsal always returns before making any request. A live run revalidates
// the exact approval and never retries a write of uncertain outcome.
func (g githubClient) closeBait(ctx context.Context, approved githubPermit, reason string, rehearsal bool) githubResult {
	if rehearsal {
		return githubResult{Message: "Rehearsal only. No GitHub request was made."}
	}
	if approved.PRID == 0 {
		return githubResult{Message: "No exact PR approval was supplied."}
	}
	ok := false
	for _, r := range githubReasons {
		if r == reason {
			ok = true
			break
		}
	}
	if !ok {
		return githubResult{Message: "The reason was not an approved built-in line."}
	}
	fresh, err := g.preview(ctx)
	if err != nil {
		return githubResult{Message: "Eligibility check failed; nothing was changed. " + err.Error()}
	}
	if fresh != approved {
		return githubResult{Message: "The PR changed since approval; nothing was changed."}
	}
	if ctx.Err() != nil {
		return githubResult{Message: "The request was disarmed before the close."}
	}
	t := g.config.Target
	num := strconv.Itoa(t.Number)
	var closed githubPR
	if err = g.request(ctx, http.MethodPatch, t.path()+"/pulls/"+num, map[string]string{"state": "closed"}, &closed); err != nil {
		return githubResult{Message: "The close was not verified. Check the PR in GitHub; no retry was attempted. " + err.Error()}
	}
	if closed.ID != approved.PRID || closed.State != "closed" || closed.Merged {
		return githubResult{Message: "GitHub did not confirm the expected close. No comment was attempted."}
	}
	if ctx.Err() != nil {
		return githubResult{Closed: true, Message: "GitHub confirmed the close. The reason was not posted."}
	}
	// This endpoint is GitHub's documented PR conversation-comment endpoint.
	if err = g.request(ctx, http.MethodPost, t.path()+"/issues/"+num+"/comments", map[string]string{"body": reason}, nil); err != nil {
		return githubResult{Closed: true, Message: "GitHub confirmed the close. The reason was not confirmed; check the PR. " + err.Error()}
	}
	return githubResult{Closed: true, Commented: true, Message: "GitHub confirmed the close and the posted reason."}
}
