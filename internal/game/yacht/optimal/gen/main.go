// Command gen solves both Yacht rulesets and writes the tables the server
// embeds. Run from internal/game/yacht via `go generate`.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"webboardgames/internal/game/yacht/optimal"
)

func main() {
	out := flag.String("out", "optimaldata", "directory for the table files")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, rs := range []struct {
		name  string
		rules optimal.Rules
	}{{"clubhouse", optimal.Clubhouse}, {"classic", optimal.Classic}} {
		start := time.Now()
		t := optimal.Solve(rs.rules)
		path := filepath.Join(*out, rs.name+".bin.gz")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := t.Encode(f); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: expected score %.2f, solved in %s -> %s\n", rs.name, t.Value(0, 0), time.Since(start).Round(time.Millisecond), path)
	}
}
