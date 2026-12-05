package main

import "testing"

func TestMoveItems(t *testing.T) {
	got := moveItems([]string{"A", "B", "C", "D"}, 0, 2)
	want := []string{"B", "C", "A", "D"}
	if !eq(got, want) {
		t.Fatalf("down: %v", got)
	}
	got = moveItems([]string{"A", "B", "C", "D"}, 3, 1)
	want = []string{"A", "D", "B", "C"}
	if !eq(got, want) {
		t.Fatalf("up: %v", got)
	}
	got = moveItems([]string{"A", "B"}, 0, 0)
	if !eq(got, []string{"A", "B"}) {
		t.Fatalf("noop: %v", got)
	}
}

func TestDragTarget(t *testing.T) {
	if dragTarget(2, 9, 72, 72) != 3 {
		t.Fatal(dragTarget(2, 9, 72, 72))
	}
	if dragTarget(2, 9, -144, 72) != 0 {
		t.Fatal(dragTarget(2, 9, -144, 72))
	}
	if dragTarget(8, 9, 500, 72) != 8 {
		t.Fatal("clamp high")
	}
	if dragTarget(0, 9, -40, 72) != 0 {
		t.Fatal("clamp low")
	}
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
