package main

import (
	"os"
	"regexp"
	"testing"

	"webboardgames/internal/room"
)

// Every reaction button on the page must be one the server passes on.
func TestReactionButtonsAreAllowed(t *testing.T) {
	page, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(`data-emoji="([^"]+)"`).FindAllStringSubmatch(string(page), -1)
	if len(found) == 0 {
		t.Fatal("no reaction buttons found")
	}
	for _, m := range found {
		if !room.ReactionAllowed(m[1]) {
			t.Errorf("reaction %s has a button but the server refuses it", m[1])
		}
	}
}
