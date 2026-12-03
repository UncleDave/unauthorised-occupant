package main

import (
	"math/rand"
	"time"
)

// Each resident project has a disposition that also biases the little visits
// between its scheduled beats. Stories contain only curiously named props
// and app-owned documents, never OS or network actions.
type agenda struct {
	beats  []Event
	asides []Event
}

var agendaNames = []string{"planning", "parallel", "livestock"}
var agendas = map[string]agenda{
	"planning": {
		[]Event{{Kind: "measure", Text: "This is the initial survey. Do not straighten anything."}, {Kind: "bean", Text: "The corner has been approved for occupation."}, {Kind: "memo", Arg: "agenda-planning", Text: "The plans did not make provision for an owner."}},
		[]Event{{Kind: "measure"}, {Kind: "speak", Text: "I have received an objection from the other side of the wall."}, {Kind: "peek"}},
	},
	"parallel": {
		[]Event{{Kind: "peek", Text: "Someone has been using my hat."}, {Kind: "chase"}, {Kind: "memo", Arg: "agenda-parallel", Text: "I have agreed to a mutual non-recognition pact."}},
		[]Event{{Kind: "hat", Text: "If asked, this is my original head."}, {Kind: "peek"}, {Kind: "speak", Text: "I haven't been over there for years."}},
	},
	"livestock": {
		[]Event{{Kind: "speak", Text: "Have you ever heard something large clear its throat?"}, {Kind: "horse", Text: "A correction has been made to the horse register."}, {Kind: "memo", Arg: "agenda-livestock", Text: "There are no longer grounds to search the premises."}},
		[]Event{{Kind: "silent"}, {Kind: "speak", Text: "The noise was listed explicitly in the survey."}, {Kind: "peek"}},
	},
}

func (m *Memory) agendaVisit(now time.Time, r *rand.Rand) (Event, bool) {
	if m.AgendaDue.IsZero() {
		id := agendaNames[r.Intn(len(agendaNames))]
		if id == m.Agenda {
			for _, other := range agendaNames {
				if other != id {
					id = other
					break
				}
			}
		}
		m.Agenda = id
		m.AgendaStep = 0
		m.AgendaDue = now.Add(agendaDelay(r, m.Rehearsal))
		return Event{}, false
	}
	if now.Before(m.AgendaDue) {
		return Event{}, false
	}
	arc, ok := agendas[m.Agenda]
	if !ok || m.AgendaStep < 0 || m.AgendaStep >= len(arc.beats) {
		m.AgendaDue = time.Time{}
		return Event{}, false
	}
	e := arc.beats[m.AgendaStep]
	// When a planned window would break the cooldown, keep the beat pending;
	// background quiet moments can still occur.
	if e.Kind == "memo" || e.Kind == "horse" {
		if until := m.LastBig.Add(cooldown(m.Rehearsal)); until.After(now) {
			m.AgendaDue = until
			return Event{}, false
		}
		m.LastBig = now
	}
	e.At = m.AgendaDue
	m.AgendaStep++
	m.AgendaDue = now.Add(agendaDelay(r, m.Rehearsal))
	return e, true
}
func agendaDelay(r *rand.Rand, rehearsal bool) time.Duration {
	if rehearsal {
		return between(r, 45*time.Second, 2*time.Minute)
	}
	return between(r, 12*time.Hour, 60*time.Hour)
}
func (m *Memory) chooseAside(r *rand.Rand) Event {
	if a, ok := agendas[m.Agenda]; ok && r.Intn(3) == 0 {
		return a.asides[r.Intn(len(a.asides))]
	}
	return quiet[r.Intn(len(quiet))]
}

// Claim a durable callback before animating. If the scene is aborted or the
// process is killed before the point of action, the saved claim is replayed.
// Commit its claim before an effect, rather than automatically retry an effect
// of unknown outcome after a crash at the point of action.
func (m *Memory) claim(now time.Time, r *rand.Rand, skip bool) Event {
	if m.Pending != nil {
		return *m.Pending
	}
	e := m.pick(now, r, skip)
	if !e.At.IsZero() {
		m.Pending = &e
	}
	return e
}
func (m *Memory) startClaim(e Event) bool {
	if m.Pending == nil || !sameEvent(*m.Pending, e) {
		return false
	}
	m.Pending = nil
	return true
}

func sameEvent(x, y Event) bool {
	return x.Kind == y.Kind && x.Text == y.Text && x.Arg == y.Arg && x.At.Equal(y.At)
}
