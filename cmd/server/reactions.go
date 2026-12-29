package main

import (
	"bytes"
	"io/fs"
	"log"
	"strings"
)

// hasReaction reports whether the page has a button for this reaction. It reads
// the page as it is now, so new buttons work without a restart.
func hasReaction(web fs.FS, emoji string) bool {
	if emoji == "" || len(emoji) > 32 || strings.ContainsAny(emoji, `"<>`) {
		return false
	}
	page, err := fs.ReadFile(web, "index.html")
	if err != nil {
		log.Printf("reactions: %v", err)
		return false
	}
	return bytes.Contains(page, []byte(`data-emoji="`+emoji+`"`))
}
