package seti

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// The card list in the rules window reads seti/cards.json, so that it opens
// without a room. After changing a card write it anew:
//
//	UPDATE=1 go test ./internal/game/seti -run TestCardBook
func TestCardBook(t *testing.T) {
	type pact struct {
		Name   string `json:"name"`
		Danger int    `json:"danger"`
		Cond   string `json:"cond"`
		Points int    `json:"points"`
	}
	var book struct {
		Cards []CardView `json:"cards"`
		Pacts []pact     `json:"pacts"`
	}
	book.Cards = cardViews
	for _, e := range exertians {
		book.Pacts = append(book.Pacts, pact{e.Name, e.Danger, sayCond(e.Cond), e.Points})
	}
	var want bytes.Buffer
	enc := json.NewEncoder(&want)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(book); err != nil {
		t.Fatal(err)
	}
	const file = "../../../cmd/server/web/seti/cards.json"
	if os.Getenv("UPDATE") != "" {
		if err := os.WriteFile(file, want.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want.Bytes()) {
		t.Error("cards.json is out of date, see the comment above")
	}
}
