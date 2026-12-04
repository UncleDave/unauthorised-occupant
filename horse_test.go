package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLivestockAnswerSchedulesAVisualPayoffAndDelayedPrinter(t *testing.T) {
	m := newMemory()
	m.Question = "livestock"
	if !m.answer(2, time.Now(), rng()) {
		t.Fatal("livestock question didn't accept answer")
	}
	if len(m.Queue) != 2 || m.Queue[0].Arg != horseWitness || m.Queue[0].Kind != "horse" ||
		m.Queue[1].Arg != horsePrinter || !m.Queue[1].At.After(m.Queue[0].At) {
		t.Fatalf("unexpected callback sequence: %+v", m.Queue)
	}
	if !strings.Contains(horsePremise(m.Answers["livestock"]), "Legally, no") {
		t.Fatal("the setup should use the quoted answer")
	}
	if m.bookHorse(Event{Kind: "horse", Arg: horsePreview}) || m.Horses != 17 || !m.bookHorse(m.Queue[0]) || m.Horses != 16 {
		t.Fatal("only a real appearance should change the register")
	}
	for _, tc := range []struct {
		t               float64
		visible, reveal bool
	}{{0, false, false}, {4, true, false}, {7, false, true}} {
		_, v, r := horseBeat(tc.t)
		if v != tc.visible || r != tc.reveal {
			t.Errorf("wrong beat at %v", tc.t)
		}
	}
	if m.DesktopEvidence {
		t.Fatal("desktop writing must be disabled initially")
	}
}

func TestDesktopEvidenceOnlyAddsNewFile(t *testing.T) {
	d := t.TempDir()
	first := "OCCUPANT - IAN TEST PAGE.txt"
	if err := os.WriteFile(filepath.Join(d, first), []byte("keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	name, err := writePrinterReport(d)
	if err != nil || name == first {
		t.Fatalf("bad output: %q, %v", name, err)
	}
	if original, _ := os.ReadFile(filepath.Join(d, first)); string(original) != "keep me" {
		t.Fatal("existing file was modified")
	}
	if body, _ := os.ReadFile(filepath.Join(d, name)); string(body) != printerReport {
		t.Fatal("generated file content differs")
	}
}
