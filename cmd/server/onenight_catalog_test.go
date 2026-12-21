package main

import (
	"encoding/json"
	"strings"
	"testing"

	"webboardgames/internal/game/onenight"
)

// TestOneNightCatalogMatchesServer keeps the lobby's role list in
// web/onenight.js equal to the engine's roles (the lobby draws it before any
// game snapshot exists).
func TestOneNightCatalogMatchesServer(t *testing.T) {
	src, err := embeddedWeb.ReadFile("web/onenight.js")
	if err != nil {
		t.Fatal(err)
	}
	var js []onenight.RoleMeta
	in := false
	for _, line := range strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "window.ONENIGHT_ROLES = [":
			in = true
		case in && line == "];":
			in = false
		case in:
			var r onenight.RoleMeta
			if err := json.Unmarshal([]byte(strings.TrimSuffix(line, ",")), &r); err != nil {
				t.Fatalf("parse %q: %v", line, err)
			}
			js = append(js, r)
		}
	}
	if len(js) != len(onenight.AllRoles) {
		t.Fatalf("onenight.js lists %d roles, server has %d", len(js), len(onenight.AllRoles))
	}
	for i, r := range onenight.AllRoles {
		if js[i] != r {
			t.Fatalf("role %d differs:\n js:     %+v\n server: %+v", i, js[i], r)
		}
	}
}
