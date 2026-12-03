package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalAuditBoundedAndNewestFirst(t *testing.T) {
	d := t.TempDir()
	for i := 0; i < maxAudit+2; i++ {
		e := actionRecord{At: time.Now(), Action: "Window nudge", Result: "Requested", Recovery: "Undo last nudge"}
		if i == 0 {
			e.Result = "too old"
		}
		if i == maxAudit+1 {
			e.Result = "the latest"
		}
		if err := appendAction(d, e); err != nil {
			t.Fatal(err)
		}
	}
	s, err := actionSummary(d)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s, "too old") || strings.Count(s, "Window nudge") != maxAudit || strings.Index(s, "the latest") >= strings.Index(s, "Requested") {
		t.Fatal(s)
	}
}
func TestAuditRejectsSymlink(t *testing.T) {
	d := t.TempDir()
	outside := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(outside, []byte("my notes"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(d, auditPath)); err != nil {
		t.Skip(err)
	}
	if err := appendAction(d, actionRecord{}); err == nil {
		t.Fatal("symlink accepted")
	}
	b, _ := os.ReadFile(outside)
	if string(b) != "my notes" {
		t.Fatal("wrote outside journal")
	}
}
