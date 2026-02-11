package game

import "testing"

func TestVectorAdd(t *testing.T) {
	got := (Vector{X: 1, Y: 2}).Add(Vector{X: 3, Y: 4})
	want := Vector{X: 4, Y: 6}
	if got != want {
		t.Fatalf("Add: got %+v want %+v", got, want)
	}
}
