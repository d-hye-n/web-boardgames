package london

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"reflect"
	"testing"
)

// The browser has its own copy of everything that never changes; it must be
// the same game.
const webData = `
global.window = { WBGUtil: { esc: (s) => s } };
global.document = { body: null, createElement: () => ({ firstChild: null }) };
require(process.argv[1]);
const S = window.London;
const bits = (kinds) => kinds.reduce((m, k) => m | (1 << k), 0);
console.log(JSON.stringify({
  kinds: S.KINDS.map((k) => k.key + " " + k.name),
  nodes: S.NODES.map((n) => ({ Key: n.key, Name: n.name, Region: n.region, Slots: n.slots.map(bits) })),
  mat: S.MAT.map((pile) => pile.map((s) => ({ Level: s.level, Money: s.money, Coal: s.coal, Iron: s.iron, Beer: s.beer, VP: s.vp,
    Income: s.income, Link: s.link, Cubes: s.cubes, Boat: s.boat, Rail: s.rail, Fixed: s.fixed }))),
  slots: S.SLOTS.map((s) => ({ Node: s.node, Set: bits(s.kinds) })),
  roads: S.ROADS.map((r) => ({ Ends: r.ends, Boat: r.boat, Rail: r.rail })),
  ports: S.NODES.filter((n) => n.id >= S.FIRST_PORT).map((n) => ({ Node: n.id, Spaces: S.PORTS[n.key].spaces, MinPlayers: S.PORTS[n.key].from })),
  cards: Array.from({ length: 27 }, (_, c) => (c < 20 || c === S.CARD.anyTown ? 0 : bits(S.CARD_KINDS[c]))),
}));
`

func TestWebDataMatches(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	type webNode struct {
		Key, Name, Region string
		Slots             []int
	}
	type webRoad struct {
		Ends       []int8
		Boat, Rail bool
	}
	type webPort struct {
		Node, Spaces, MinPlayers int
	}
	type data struct {
		Kinds []string
		Nodes []webNode
		Mat   [][]spec
		Slots []slotDef
		Roads []webRoad
		Ports []webPort
		Cards []int
	}
	var want data
	for k := range numKinds {
		want.Kinds = append(want.Kinds, kindKeys[k]+" "+kindLabel[k])
		want.Mat = append(want.Mat, mat[k])
	}
	for _, n := range nodes {
		w := webNode{n.Key, n.Name, n.Region, []int{}}
		for _, s := range n.Slots {
			w.Slots = append(w.Slots, int(s))
		}
		want.Nodes = append(want.Nodes, w)
	}
	want.Slots = slotDefs[:]
	for _, l := range linkDefs {
		want.Roads = append(want.Roads, webRoad{l.Ends, l.Boat, l.Rail})
	}
	for _, p := range ports {
		want.Ports = append(want.Ports, webPort{int(p.Node), p.Spaces, p.MinPlayers})
	}
	for c := int8(0); c < numCards; c++ {
		kinds := 0
		if c >= numTowns && c != cardAnyTown {
			kinds = int(cardKinds(c))
		}
		want.Cards = append(want.Cards, kinds)
	}

	cmd := exec.Command(node, "-e", webData, "../../../cmd/server/web/london-core.js")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err, stderr.String())
	}
	var got data
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	for f := range g.NumField() {
		name := g.Type().Field(f).Name
		a, b := g.Field(f), w.Field(f)
		if a.Len() != b.Len() {
			t.Errorf("%s: %d in the browser, %d in the engine", name, a.Len(), b.Len())
			continue
		}
		for i := range a.Len() {
			if x, y := a.Index(i).Interface(), b.Index(i).Interface(); !reflect.DeepEqual(x, y) {
				t.Errorf("%s %d: browser %+v, engine %+v", name, i, x, y)
			}
		}
	}
}
