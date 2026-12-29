package main

import (
	"testing"

	"webboardgames/internal/game"
)

// TestCatalogIsInBuildOrder keeps the lobby in the order games were built,
// not alphabetical by ID (which used to push 요트 다이스 to the end).
func TestCatalogIsInBuildOrder(t *testing.T) {
	want := []string{"yacht", "blinddice", "splendor", "island", "tabula", "onenight", "robots", "numcode", "bwduel", "vegas", "kamchatka", "seti", "london", "secrethitler", "blackjack", "hitstay", "mancala", "wallgo"}
	got := game.List()
	if len(got) != len(want) {
		t.Fatalf("catalog has %d games, want %d", len(got), len(want))
	}
	for i, d := range got {
		if d.ID != want[i] {
			t.Fatalf("position %d = %s, want %s (full: %v)", i, d.ID, want[i], ids(got))
		}
	}
}

func ids(defs []game.Definition) []string {
	out := make([]string, len(defs))
	for i, d := range defs {
		out[i] = d.ID
	}
	return out
}
