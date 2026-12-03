package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func rng() *rand.Rand { return rand.New(rand.NewSource(42)) }

func TestFirstQuestionAndCallbackSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 3, 14, 0, 0, 0, time.Local)
	m := newMemory()
	if e := m.pick(now, rng(), false); e.Kind != "ask" || m.Question != "geese" {
		t.Fatalf("first event: %+v", e)
	}
	if m.answer(99, now, rng()) {
		t.Fatal("accepted invalid answer")
	}
	if !m.answer(2, now, rng()) {
		t.Fatal("failed to record choice")
	}
	if len(m.Queue) != 2 || !m.Queue[1].At.After(m.Queue[0].At) {
		t.Fatalf("ordering: %+v", m.Queue)
	}
	if m.Queue[0].At.Sub(now) < 30*time.Hour {
		t.Fatal("not delayed")
	}
	if err := saveMemory(dir, m); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadMemory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Answers["geese"] != "Only on probation" {
		t.Fatalf("lost answer: %+v", loaded.Answers)
	}
	e := loaded.pick(now, rng(), true)
	if e.Kind != "speak" {
		t.Fatalf("first callback: %+v", e)
	}
	e = loaded.pick(now, rng(), true)
	name, body := loaded.document(e)
	if name != "AVIAN_RULING.txt" || !strings.Contains(body, "Only on probation") {
		t.Fatalf("wrong ruling: %s %s", name, body)
	}
	if len(loaded.Queue) != 0 {
		t.Fatal("callback repeated")
	}
}
func TestNormalClockNeverSelectsFutureCallbackEarly(t *testing.T) {
	m := newMemory()
	m.Question = "geese"
	now := time.Now()
	m.Queue = []Event{{Kind: "memo", Arg: "avian", At: now.Add(2 * time.Hour)}}
	r := rng()
	for i := 0; i < 100; i++ {
		e := m.pick(now, r, false)
		if e.Arg == "avian" || len(m.Queue) != 1 {
			t.Fatal("callback fired before it was due")
		}
	}
}
func TestRehearsalTiming(t *testing.T) {
	m := newMemory()
	m.Rehearsal = true
	m.Question = "livestock"
	now := time.Now()
	m.answer(0, now, rng())
	d := m.Queue[0].At.Sub(now)
	if d < 30*time.Second || d > 90*time.Second {
		t.Fatal(d)
	}
}
func TestBackupAndNoSilentReset(t *testing.T) {
	d := t.TempDir()
	m := newMemory()
	m.LastAction = "last.txt"
	if err := saveMemory(d, m); err != nil {
		t.Fatal(err)
	}
	m.LastAction = "new.txt"
	if err := saveMemory(d, m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "memory.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	old, err := loadMemory(d)
	if err != nil || old.LastAction != "last.txt" {
		t.Fatalf("backup: %+v %v", old, err)
	}
	if err := os.WriteFile(filepath.Join(d, "memory.bak"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMemory(d); err == nil {
		t.Fatal("silently reset corrupt state")
	}
}
func TestFileConfiscationAndRestoreNeverOverwrite(t *testing.T) {
	d := t.TempDir()
	if err := initDesk(d); err != nil {
		t.Fatal(err)
	}
	sample := filepath.Join(d, "Bait", sampleName)
	b, err := os.ReadFile(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err = confiscate(d, sampleName); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(sample); !os.IsNotExist(err) {
		t.Fatal("file still in bait")
	}
	receipt := filepath.Join(d, "Bait", sampleName+".receipt.txt")
	if _, err = os.Stat(receipt); err != nil {
		t.Fatal(err)
	}
	if len(items(d, "Bait")) != 0 {
		t.Fatal("receipt selected as bait")
	}
	if err = os.WriteFile(sample, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = recoverFile(d, sampleName); !os.IsExist(err) {
		t.Fatalf("overwrote collision: %v", err)
	}
	current, _ := os.ReadFile(sample)
	if string(current) != "different" {
		t.Fatal("existing file changed")
	}
	if err = os.Remove(sample); err != nil {
		t.Fatal(err)
	}
	if err = recoverFile(d, sampleName); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(sample)
	if err != nil || string(restored) != string(b) {
		t.Fatal("restore did not preserve bytes")
	}
}
func TestVaultRejectsTraversalAndRedirects(t *testing.T) {
	d := t.TempDir()
	if err := initDesk(d); err != nil {
		t.Fatal(err)
	}
	if err := confiscate(d, "../memory.json"); err == nil {
		t.Fatal("accepted traversal")
	}
	if err := confiscate(d, "C:\\private.txt"); err == nil {
		t.Fatal("accepted absolute name")
	}
	outside := t.TempDir()
	private := filepath.Join(outside, "private.txt")
	if err := os.WriteFile(private, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	fileLink := filepath.Join(d, "Bait", "a-link")
	if err := os.Symlink(private, fileLink); err != nil {
		t.Skip(err)
	}
	if err := confiscate(d, "a-link"); err == nil {
		t.Fatal("accepted symlink bait")
	}
	if err := os.RemoveAll(filepath.Join(d, "Stash")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(d, "Stash")); err != nil {
		t.Skip(err)
	}
	if err := confiscate(d, sampleName); err == nil {
		t.Fatal("accepted redirected stash")
	}
	if _, err := os.Stat(filepath.Join(outside, sampleName)); !os.IsNotExist(err) {
		t.Fatal("created a file outside the vault")
	}
}
func TestOfficeNeverOverwrites(t *testing.T) {
	d := t.TempDir()
	if err := initDesk(d); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		n, err := createDatedDocument(d, "RULING.txt", fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
		if i > 0 && n == "RULING.txt" {
			t.Fatal("overwrote existing work")
		}
	}
	b, err := os.ReadFile(filepath.Join(d, "Office", "RULING.txt"))
	if err != nil || string(b) != "0" {
		t.Fatal("original changed")
	}
}
func TestTurningOffBrowserSuppressesSpontaneousTabs(t *testing.T) {
	m := newMemory()
	m.Browser = false
	m.Question = "geese"
	r := rng()
	base := time.Now()
	for i := 0; i < 500; i++ {
		if m.pick(base.Add(time.Duration(i)*7*time.Hour), r, false).Kind == "browser" {
			t.Fatal("browser event after turning surprise tabs off")
		}
	}
}

func TestFreshProfileSchedulesOnlyAllowlistedBrowserPranks(t *testing.T) {
	m := newMemory()
	if !m.Browser || !m.Office || !m.SurpriseNudges || !m.SurpriseCloses || m.Rehearsal || m.Paused {
		t.Fatalf("unexpected defaults: %+v", m)
	}
	m.Question = "geese"
	r := rng()
	base := time.Now()
	seen := map[string]int{}
	for i := 0; i < 500; i++ {
		event := m.pick(base.Add(time.Duration(i)*7*time.Hour), r, false)
		switch event.Kind {
		case "browser":
			if _, ok := websites[event.Arg]; !ok {
				t.Fatalf("unknown website key: %s", event.Arg)
			}
			seen["browser"]++
		case "surpriseNudge", "surpriseClose":
			seen[event.Kind]++
		case "github-close", "nudge", "close":
			t.Fatalf("target-specific action scheduled without enrollment: %s", event.Kind)
		}
	}
	for _, k := range []string{"browser", "surpriseNudge", "surpriseClose"} {
		if seen[k] == 0 {
			t.Fatalf("enabled event never scheduled: %s", k)
		}
	}
}

func TestExistingProfilePreservesSettingsUntilPresetChosen(t *testing.T) {
	dir := t.TempDir()
	m := newMemory()
	m.Browser, m.Office, m.SurpriseNudges, m.SurpriseCloses, m.Paused = false, false, false, false, true
	m.Horses = 11
	m.Answers["department"] = "Misplaced Furniture"
	if err := saveMemory(dir, m); err != nil {
		t.Fatal(err)
	}
	m, err := loadMemory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.Browser || m.Office || m.SurpriseNudges || m.SurpriseCloses {
		t.Fatal("upgrade enabled a disabled prank")
	}
	m.enableEverydayPranks()
	if !m.Browser || !m.Office || !m.SurpriseNudges || !m.SurpriseCloses || !m.Paused || m.Rehearsal ||
		m.Horses != 11 || m.Answers["department"] != "Misplaced Furniture" {
		t.Fatalf("preset changed something other than the prank toggles: %+v", m)
	}
}

func TestTurningOffSurpriseWindowPranksSuppressesScheduling(t *testing.T) {
	m := newMemory()
	m.Question = "geese"
	m.SurpriseNudges, m.SurpriseCloses = false, false
	r := rng()
	base := time.Now()
	for i := 0; i < 500; i++ {
		switch m.pick(base.Add(time.Duration(i)*7*time.Hour), r, false).Kind {
		case "surpriseClose", "surpriseNudge":
			t.Fatal("disabled surprise window prank was scheduled")
		}
	}
}
