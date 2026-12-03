package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

type modelConfig struct {
	Model  string
	Server string
}

func localConfig() (modelConfig, bool) {
	model := strings.TrimSpace(os.Getenv("OCCUPANT_LOCAL_MODEL"))
	if model == "" || len(model) > 120 {
		return modelConfig{}, false
	}
	service := os.Getenv("OCCUPANT_LOCAL_SERVER")
	host := "http://127.0.0.1:11434"
	switch service {
	case "", "ollama":
	case "lmstudio":
		host = "http://127.0.0.1:1234"
	default:
		return modelConfig{}, false
	}
	return modelConfig{Model: model, Server: host}, true
}

type beat struct {
	Kind  string `json:"kind"`
	Text  string `json:"text,omitempty"`
	Hours int    `json:"hours,omitempty"`
}
type modelAnswer struct {
	Now   beat   `json:"now"`
	Later []beat `json:"later,omitempty"`
}
type generatedPlan struct {
	Event  Event
	Future []Event
}

var modelSystem = `You are the inexplicably resident official of a Windows desktop. You are living an opaque second life, not performing stand-up. Invent a mix of pointless physical actions and eerily specific administrative observations. Respond with JSON only, in this shape: {"now":{"kind":"speak","text":"The second door has been ruled inadmissible."},"later":[{"kind":"speak","text":"Stop knocking on the wall.","hours":36}]}. Optional later array: zero to two connected callbacks, ordered by unique increasing hours in the range 6 to 144. Prefer a single quiet beat, or do something silent, most of the time. For "now" use kind speak, silent, measure, peek, chase, hat, or bean. For "later" use kind speak, hat, or memo. Speech, hats and memos need one short, deadpan line; at most 115 characters. No links, commands, requests for private data, threats or real insults. No greeting, explanation, winks, or puns. Memos represent private fictional documents and their text is the single line written into the document.`

func modelPlan(c modelConfig, fallback Event, rehearsal bool) generatedPlan {
	body, _ := json.Marshal(map[string]any{"model": c.Model, "messages": []map[string]string{{"role": "system", "content": modelSystem}, {"role": "user", "content": "You have a moment to do something unaccountable."}}, "max_tokens": 340, "temperature": 0.95, "stream": false})
	tr := &http.Transport{DisableKeepAlives: true}
	client := http.Client{Timeout: 14 * time.Second, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Post(c.Server+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	no := generatedPlan{Event: fallback}
	if err != nil {
		return no
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return no
	}
	var out struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if json.NewDecoder(io.LimitReader(res.Body, 48<<10)).Decode(&out) != nil || len(out.Choices) == 0 {
		return no
	}
	return parseModelPlan(out.Choices[0].Message.Content, fallback, time.Now(), rehearsal)
}
func parseModelPlan(s string, fallback Event, now time.Time, rehearsal bool) generatedPlan {
	no := generatedPlan{Event: fallback}
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") && strings.HasSuffix(s, "```") {
		s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "```json"), "```"))
	}
	var wire modelAnswer
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if dec.Decode(&wire) != nil || dec.Decode(&struct{}{}) != io.EOF || wire.Now.Hours != 0 || len(wire.Later) > 2 {
		return no
	}
	event, ok := beatEvent(wire.Now, false)
	if !ok {
		return no
	}
	g := generatedPlan{Event: event}
	prev := 5
	for _, b := range wire.Later {
		if b.Hours <= prev || b.Hours > 144 {
			return no
		}
		prev = b.Hours
		e, ok := beatEvent(b, true)
		if !ok {
			return no
		}
		delay := time.Duration(b.Hours) * time.Hour
		if rehearsal {
			delay = time.Duration(b.Hours) * time.Second
		}
		e.At = now.Add(delay)
		g.Future = append(g.Future, e)
	}
	return g
}
func beatEvent(b beat, later bool) (Event, bool) {
	e := Event{Kind: b.Kind}
	switch b.Kind {
	case "speak", "hat", "memo":
		if b.Kind == "memo" && !later {
			return Event{}, false
		}
		t := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
				return ' '
			}
			return r
		}, b.Text))
		if len([]rune(t)) > 115 || t == "" || strings.Contains(t, "://") {
			return Event{}, false
		}
		e.Text = t
		if b.Kind == "memo" {
			e.Arg = "model-office"
		}
	case "silent", "measure", "peek", "chase", "bean":
		if later {
			return Event{}, false
		}
	default:
		return Event{}, false
	}
	return e, true
}
