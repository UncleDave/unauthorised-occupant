package main

import (
	"math/rand"
	"time"
)

func (m *Memory) beanPoke(now time.Time, r *rand.Rand) (Event, bool) {
	if !m.Bean || m.Paused || (!m.LastBeanPoke.IsZero() && now.Sub(m.LastBeanPoke) < 8*time.Second) {
		return Event{}, false
	}
	m.LastBeanPoke = now
	m.BeanPokes = min(max(m.BeanPokes, 0)+1, 1000000)
	lines := [...]string{
		"I saw that.",
		"It was bearing a load before you got involved.",
		"Fine. We’ll need to get this in writing.",
		"Your relationship with the bean is now a matter of record.",
	}
	if m.BeanPokes == 3 {
		m.Queue = append(m.Queue, Event{Kind: "memo", Arg: "bean-inspection", Text: "There has been a development in the bean matter.", At: now.Add(callbackDelay(r, m.Rehearsal))})
	}
	return Event{Kind: "speak", Arg: "bean-poke", Text: lines[min(m.BeanPokes-1, len(lines)-1)]}, true
}
