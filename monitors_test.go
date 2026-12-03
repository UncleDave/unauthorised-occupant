package main

import (
	"reflect"
	"testing"
)

func TestAlternateDisplays(t *testing.T) {
	primary := displayBox{0, 0, 3840, 2160}
	left := displayBox{-1920, -180, 0, 900}
	right := displayBox{3840, 0, 5760, 1080}
	for _, tc := range []struct {
		name     string
		all      []displayBox
		occupied displayBox
		want     []int
	}{
		{"single display", []displayBox{primary}, primary, nil},
		{"clone", []displayBox{primary, primary}, primary, nil},
		{"borderless 4K game", []displayBox{left, primary}, primary, []int{0}},
		{"spanning fullscreen", []displayBox{left, primary, right}, displayBox{0, 0, 5760, 2160}, []int{0}},
		{"ordinary desktop", []displayBox{left, primary, right}, displayBox{}, []int{0, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := alternateDisplays(tc.all, primary, tc.occupied); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v; want %v", got, tc.want)
			}
		})
	}
}

func TestRoamingVisitsExcludeTriggersAndInteractiveScenes(t *testing.T) {
	for _, kind := range []string{"ask", "measure", "browser", "file", "memo", "github-close", "closeMemo", "nudge", "close", "surpriseNudge", "surpriseClose", "chase"} {
		if canRoam(kind) {
			t.Errorf("%s unexpectedly allowed to roam", kind)
		}
	}
	for _, kind := range []string{"silent", "speak", "peek"} {
		if !canRoam(kind) {
			t.Errorf("%s can't roam", kind)
		}
	}
	left := displayBox{-1920, -180, 0, 900}
	if left.contains(displayBox{-90, 12, 15, 103}) || !left.contains(displayBox{-105, 12, 0, 103}) {
		t.Fatal("sprite should stop at the seam")
	}
}
