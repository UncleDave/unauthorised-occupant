package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAgendaSurvivesRestartAndKeepsItsOwnCadence(t *testing.T) {
	m := newMemory()
	now := time.Now()
	m.Agenda = "parallel"
	m.AgendaDue = now.Add(time.Hour)
	d := t.TempDir()
	if _, ok := m.agendaVisit(now, rng()); ok {
		t.Fatal("agenda ran early")
	}
	if err := saveMemory(d, m); err != nil {
		t.Fatal(err)
	}
	restored, err := loadMemory(d)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := restored.agendaVisit(now.Add(time.Hour), rng())
	if !ok || e.Kind != "peek" || restored.AgendaStep != 1 {
		t.Fatalf("%+v %+v", e, restored)
	}
	if next, ok := restored.agendaVisit(now.Add(time.Hour), rng()); ok {
		t.Fatalf("immediately repeated %+v", next)
	}
	e, ok = restored.agendaVisit(restored.AgendaDue, rng())
	if !ok || e.Kind != "chase" || restored.AgendaStep != 2 {
		t.Fatalf("%+v %+v", e, restored)
	}
}
func TestPromisedCallbackRecoveredAfterInterruptedEntrance(t *testing.T) {
	now := time.Now()
	m := newMemory()
	m.Queue = []Event{{Kind: "memo", Arg: "avian", At: now}}
	e := m.claim(now, rng(), false)
	if m.Pending == nil || len(m.Queue) != 0 {
		t.Fatal("event was not claimed")
	}
	dir := t.TempDir()
	if err := saveMemory(dir, m); err != nil {
		t.Fatal(err)
	}
	restarted, err := loadMemory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := restarted.claim(now, rng(), false); !sameEvent(got, e) {
		t.Fatalf("lost callback %+v", got)
	}
	if !restarted.startClaim(e) || restarted.startClaim(e) {
		t.Fatal("claim was not drained exactly once")
	}
	if err := saveMemory(dir, restarted); err != nil {
		t.Fatal(err)
	}
	after, err := loadMemory(dir)
	if err != nil || after.Pending != nil || len(after.Queue) != 0 {
		t.Fatalf("duplicate callback: %+v %v", after, err)
	}
}
func TestSceneRouteReachesTargetWithoutOvershoot(t *testing.T) {
	a, b := routePoint{-90, 920}, routePoint{2100, 600}
	if p := sceneRoute(a, b, 0); p != a {
		t.Fatal(p)
	}
	if p := sceneRoute(a, b, 1); p != b {
		t.Fatal(p)
	}
	p := sceneRoute(a, b, .2)
	if p.x <= a.x || p.y < a.y-4.01 || p.y > a.y {
		t.Fatal(p)
	}
}

func TestLoadsAnExistingV01Profile(t *testing.T) {
	dir := t.TempDir()
	old := []byte(`{"Version":1,"Paused":true,"Office":true,"Answers":{"geese":"No"},"Horses":15}`)
	if err := os.WriteFile(filepath.Join(dir, "memory.json"), old, 0600); err != nil {
		t.Fatal(err)
	}
	m, err := loadMemory(dir)
	if err != nil || !m.Paused || !m.Office || m.Horses != 15 || m.Answers["geese"] != "No" || m.Pending != nil {
		t.Fatalf("%+v %v", m, err)
	}
}
