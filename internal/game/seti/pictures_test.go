package seti

import (
	"os"
	"testing"
)

// Every card has a picture of its own, named by its number.
func TestEveryCardHasAPicture(t *testing.T) {
	names := map[string]bool{}
	for _, c := range deckCards {
		if names[c.ID] {
			t.Errorf("two cards share the number %s", c.ID)
		}
		names[c.ID] = true
		if _, err := os.Stat("../../../cmd/server/web/seti/card/" + c.ID + ".webp"); err != nil {
			t.Errorf("%s %s: %v", c.ID, c.Name, err)
		}
	}
	t.Logf("%d cards", len(names))
}
