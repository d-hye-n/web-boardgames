package kamchatka

import (
	"bytes"
	"encoding/json"
	mrand "math/rand"
	"os/exec"
	"slices"
	"testing"
)

// The browser counts points by itself, to show them while a move is planned.
const webScorer = `
const fs = require("fs");
global.window = { WBGUtil: { esc: (s) => s } };
global.document = { body: null, addEventListener() {} };
require(process.argv[1]);
const K = window.Kam;
const out = JSON.parse(fs.readFileSync(0, "utf8")).map((cells) => {
  const L = K.survey(cells);
  return {
    animals: K.ANIMALS.map((_, a) => Array.from({ length: 9 }, (_, c) => K.animalScore(L, a, c).points)),
    marks: K.HABITATS.map((_, h) => Array.from({ length: 15 }, (_, c) => K.markScore(L, h, c))),
    habitats: [-1, 8, 9].map((c) => K.score(cells, [0, 0, 0, 0, 0], K.HABITATS.map(() => c), 0).habitats),
  };
});
console.log(JSON.stringify(out));
`

func TestWebScorer(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	type result struct {
		Animals  [Animals][9]int   `json:"animals"`
		Marks    [Habitats][15]int `json:"marks"`
		Habitats [3][Habitats]int  `json:"habitats"`
	}
	rng := mrand.New(mrand.NewSource(3))
	var lands [][]CellView
	var want []result
	for n := 0; n < 1500; n++ {
		start := starters[rng.Intn(len(starters))]
		b := newBoard(&start)
		for size := 4 + rng.Intn(21); b.n < size; {
			q, r := rng.Intn(9)-4, rng.Intn(9)-4
			if pos := position(q, r); b.canPut(pos) {
				b.put(allTiles[rng.Intn(len(allTiles))], rng.Intn(6), pos)
			}
		}
		// Few kinds make large groups, many kinds make mixed ones.
		kinds := rng.Perm(Animals)[:1+rng.Intn(Animals)]
		for i := 0; i < b.n; i++ {
			if rng.Intn(5) > 0 {
				b.settle(kinds[rng.Intn(len(kinds))], i)
			}
		}
		// Some landmarks, on tiles without an animal.
		for h := range b.mark {
			if c := rng.Intn(b.n); b.taken()>>c&1 == 0 && !slices.Contains(b.mark[:], int8(c)) {
				b.mark[h] = int8(c)
			}
		}
		var w result
		for a := range w.Animals {
			for c := range w.Animals[a] {
				w.Animals[a][c] = b.animalScore(a, c)
			}
		}
		for h := range w.Marks {
			for c := range w.Marks[h] {
				w.Marks[h][c] = b.markScore(h, c)
			}
			for i, c := range []int{none, 8, 9} {
				w.Habitats[i][h] = b.habitat(h, c)
			}
		}
		lands, want = append(lands, b.view()), append(want, w)
	}
	in, _ := json.Marshal(lands)
	cmd := exec.Command(node, "-e", webScorer, "../../../cmd/server/web/kamchatka-core.js")
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err, stderr.String())
	}
	var got []result
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	bad := map[string]int{}
	for i := range want {
		for a := range want[i].Animals {
			for c, w := range want[i].Animals[a] {
				if got[i].Animals[a][c] != w {
					bad[animalNames[a]+" "+"ABCDEFGFM"[c:c+1]]++
				}
			}
		}
		for h := range want[i].Marks {
			for c, w := range want[i].Marks[h] {
				if got[i].Marks[h][c] != w {
					bad[habitatNames[h]+" "+"ABCDEFGHIJKLMNO"[c:c+1]]++
				}
			}
		}
		if want[i].Habitats != got[i].Habitats {
			bad["habitats"]++
		}
	}
	if len(bad) > 0 {
		t.Error("the browser counts differently, boards per card:", bad)
	}
}
