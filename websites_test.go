package main

import (
	"math/rand"
	"net/url"
	"testing"
)

func TestWebsiteRehearsalVariesWithoutLeavingAllowlist(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	seen := map[string]bool{}
	last := "goose"
	for i := 0; i < 100; i++ {
		event := pickWebsiteRehearsal(r, last)
		if event.Kind != "browser" || event.Arg == last || event.Text == "" {
			t.Fatalf("repeated or invalid website event: %+v", event)
		}
		u, err := url.Parse(websites[event.Arg])
		if err != nil || u.Host != "en.wikipedia.org" || u.Scheme != "https" {
			t.Fatalf("unexpected destination for %s", event.Arg)
		}
		seen[event.Arg] = true
		last = event.Arg
	}
	if len(seen) != len(rehearsalWebsites) {
		t.Fatalf("only reached %d distinct destinations", len(seen))
	}
}
