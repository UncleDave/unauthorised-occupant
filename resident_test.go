package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProtectedAppUsesExactLocationAndPersistsPrivateFingerprint(t *testing.T) {
	m := newMemory()
	path := "C:/Games/IceDemo/ice.exe"
	key := quietAppKey(path)
	second := quietAppKey("D:/AnotherGame/ice.exe")
	if key != quietAppKey("c:/games/icedemo/ICE.EXE") || key == second || quietAppKey("") != "" {
		t.Fatal("incorrect executable identification")
	}
	if m.quietAppBlocks("", true) || !m.toggleQuietApp(key, "ice.exe") {
		t.Fatal("failed to protect the selected app")
	}
	d := t.TempDir()
	if err := saveMemory(d, m); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(d, "memory.json"))
	if err != nil || strings.Contains(string(raw), "IceDemo") {
		t.Fatal("full executable path must never be serialized")
	}
	m, err = loadMemory(d)
	if err != nil || !m.quietAppBlocks(key, true) || m.quietAppBlocks(second, true) ||
		!m.quietAppBlocks("", true) || m.quietAppBlocks(key, false) {
		t.Fatalf("quiet behavior invalid after restore: %v", err)
	}
	if !m.toggleQuietApp(key, "ice.exe") || m.quietAppBlocks(key, true) {
		t.Fatal("allowing visits did not remove the protection")
	}
}

func TestBeanEscalatesExactlyOnceAcrossRestarts(t *testing.T) {
	m := newMemory()
	now := time.Now()
	r := rng()
	if _, ok := m.beanPoke(now, r); ok {
		t.Fatal("bean is not installed")
	}
	m.Bean = true
	first, ok := m.beanPoke(now, r)
	if !ok || first.Arg != "bean-poke" || len(m.Queue) != 0 {
		t.Fatal("the first poke should only produce a remark")
	}
	if _, ok := m.beanPoke(now.Add(time.Second), r); ok {
		t.Fatal("rapid repeat shouldn't advance the case")
	}
	_, _ = m.beanPoke(now.Add(10*time.Second), r)
	d := t.TempDir()
	if err := saveMemory(d, m); err != nil {
		t.Fatal(err)
	}
	m, err := loadMemory(d)
	if err != nil || m.BeanPokes != 2 {
		t.Fatalf("lost bean history: %v", err)
	}
	_, _ = m.beanPoke(now.Add(20*time.Second), r)
	_, _ = m.beanPoke(now.Add(30*time.Second), r)
	if len(m.Queue) != 1 || m.Queue[0].Arg != "bean-inspection" || !m.Queue[0].At.After(now) {
		t.Fatalf("expected one delayed bean inspection, got %+v", m.Queue)
	}
	m.Paused = true
	if _, ok := m.beanPoke(now.Add(time.Minute), r); ok {
		t.Fatal("paused tenant must not react")
	}
}
