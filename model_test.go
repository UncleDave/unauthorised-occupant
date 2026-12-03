package main

import (
	"testing"
	"time"
)

func TestModelAcceptsBoundedStory(t *testing.T) {
	now := time.Now()
	fallback := Event{Kind: "speak", Text: "fallback"}
	s := `{"now":{"kind":"peek"},"later":[{"kind":"speak","text":"Do not mark it as absent.","hours":7},{"kind":"memo","text":"Admitted in retrospect.","hours":33}]}`
	p := parseModelPlan(s, fallback, now, false)
	if p.Event.Kind != "peek" || len(p.Future) != 2 || p.Future[1].Arg != "model-office" || p.Future[1].At.Sub(now) != 33*time.Hour {
		t.Fatalf("%+v", p)
	}
}
func TestModelCannotRequestRiskyActions(t *testing.T) {
	fallback := Event{Kind: "speak", Text: "fallback"}
	inputs := []string{
		`{"now":{"kind":"nudge"}}`,
		`{"now":{"kind":"browser","text":"https://example.com"}}`,
		`{"now":{"kind":"silent"},"later":[{"kind":"close","hours":24}]}`,
		`{"now":{"kind":"silent"},"later":[{"kind":"speak","text":"hi","hours":1}]}`,
		`{"now":{"kind":"silent","path":"c:\\users"}}`,
		`{"now":{"kind":"speak","text":"https://example.com"}}`,
		`{"now":{"kind":"silent"}}{}`,
	}
	for _, s := range inputs {
		p := parseModelPlan(s, fallback, time.Now(), false)
		if p.Event != fallback || len(p.Future) != 0 {
			t.Errorf("accepted %s", s)
		}
	}
}
