// Command gen solves Blind Dice and writes the table the server embeds.
// Run from internal/game/blinddice via `go generate`.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"webboardgames/internal/game/blinddice/eq"
)

func main() {
	out := flag.String("out", "eqdata/values.bin.gz", "output file")
	flag.Parse()
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	t := eq.Solve()
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err := t.Encode(f); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("equilibrium sheet total %.2f, solved in %s -> %s\n", t.StartValue(), time.Since(start).Round(time.Millisecond), *out)
}
