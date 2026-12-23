package seti

import (
	"fmt"
	"os"
	"testing"
)

// Every card has a picture of its own, named by its number; a pact by its place.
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
	for i, e := range exertians {
		if _, err := os.Stat(fmt.Sprintf("../../../cmd/server/web/seti/card/X%d.webp", i+1)); err != nil {
			t.Errorf("%s: %v", e.Name, err)
		}
	}
	t.Logf("%d cards, %d pacts", len(names), len(exertians))
}
