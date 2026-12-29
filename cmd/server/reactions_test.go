package main

import (
	"testing"
	"testing/fstest"
)

func TestReactionsComeFromThePage(t *testing.T) {
	web := fstest.MapFS{"index.html": {Data: []byte(`<button data-emoji="🎲" type="button">`)}}
	for emoji, want := range map[string]bool{"🎲": true, "👍": false, "": false, `🎲" type="button`: false} {
		if got := hasReaction(web, emoji); got != want {
			t.Errorf("%q: %v, want %v", emoji, got, want)
		}
	}
	// A button added while the server runs works at once.
	web["index.html"].Data = append(web["index.html"].Data, `<button data-emoji="👍">`...)
	if !hasReaction(web, "👍") {
		t.Error("a new button is refused")
	}
}
