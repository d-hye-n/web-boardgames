package kamchatka

import (
	"strconv"

	"webboardgames/internal/game"
)

// TileView is a habitat tile.
type TileView struct {
	ID      int   `json:"id"`
	Habs    []int `json:"habs"`
	Animals []int `json:"animals"`
}

// CellView is a tile in a landscape. Animal and Mark are -1 when absent.
type CellView struct {
	Q       int   `json:"q"`
	R       int   `json:"r"`
	Rot     int   `json:"rot"`
	Habs    []int `json:"habs"`
	Animals []int `json:"animals"`
	Animal  int   `json:"animal"`
	Mark    int   `json:"mark"` // the habitat whose landmark stands here
}

// PairView is a tile with an animal.
type PairView struct {
	Tile   *TileView `json:"tile"`
	Animal int       `json:"animal"`
}

// GoalView is one scenario goal of a player.
type GoalView struct {
	Text string `json:"text"`
	Met  bool   `json:"met"`
}

// PlayerView is one seat; everything in this game is public.
type PlayerView struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	IsBot  bool          `json:"isBot"`
	Seat   int           `json:"seat"`
	Cells  []CellView    `json:"cells"`
	Nature int           `json:"nature"`
	Marks  [Habitats]int `json:"marks"` // landmark cards, or -1
	Supply []PairView    `json:"supply,omitempty"`
	Extra  bool          `json:"extra"`
	Turns  int           `json:"turns"` // still to come
	Last   move          `json:"last"`
	Score  Score         `json:"score"`
	Goals  []GoalView    `json:"goals,omitempty"`
}

// Snapshot is the whole table.
type Snapshot struct {
	GameID    string          `json:"gameId"`
	Seq       int             `json:"seq"`
	MySeat    int             `json:"mySeat"`
	IsMyTurn  bool            `json:"isMyTurn"`
	Finished  bool            `json:"finished"`
	Standings []game.Standing `json:"standings,omitempty"`
	Phase     string          `json:"phase"`
	Turn      int             `json:"turn"` // seat, -1 when over
	Options   Options         `json:"options"`
	Cards     [Animals]int    `json:"cards"`
	Market    []PairView      `json:"market"`
	Keys      []*TileView     `json:"keys,omitempty"`
	Offer     [][]int         `json:"offer,omitempty"`
	Triple    []int           `json:"triple,omitempty"` // slots that may be wiped for free now
	Round     int             `json:"round"`
	Rounds    int             `json:"rounds"`
	Tiles     int             `json:"tiles"` // left in the stack
	Bag       [Animals]int    `json:"bag"`
	Scenario  int             `json:"scenario"`
	Target    int             `json:"target,omitempty"` // the scenario's total
	Players   []PlayerView    `json:"players"`
	Log       []LogLine       `json:"log"`
	Tip       *Tip            `json:"tip,omitempty"`
}

func viewTile(t *tile) *TileView {
	if t == nil {
		return nil
	}
	return &TileView{ID: t.id, Habs: habitatList(t), Animals: animalList(t.animals)}
}

// habitatList is needed because JSON would turn bytes into base64.
func habitatList(t *tile) []int {
	out := make([]int, len(t.habs))
	for i, h := range t.habs {
		out[i] = int(h)
	}
	return out
}

func animalList(m uint8) []int {
	var out []int
	for a := 0; a < Animals; a++ {
		if m>>a&1 != 0 {
			out = append(out, a)
		}
	}
	return out
}

func viewPairs(ps []pair) []PairView {
	out := make([]PairView, len(ps))
	for i, p := range ps {
		out[i] = PairView{viewTile(p.tile), int(p.animal)}
	}
	return out
}

func (b *board) view() []CellView {
	out := make([]CellView, b.n)
	for i := range out {
		q, r := coords(int(b.pos[i]))
		out[i] = CellView{Q: q, R: r, Rot: int(b.rot[i]), Habs: habitatList(b.tile[i]),
			Animals: animalList(b.tile[i].animals), Animal: none, Mark: none}
		for a, on := range b.on {
			if on>>i&1 != 0 {
				out[i].Animal = a
			}
		}
		for h, c := range b.mark {
			if int(c) == i {
				out[i].Mark = h
			}
		}
	}
	return out
}

// Snapshot implements game.Game.
func (g *Game) Snapshot(viewerID string, showTips bool) any {
	n := len(g.players)
	me := g.seat(viewerID)
	s := Snapshot{
		GameID: GameID, Seq: g.seq, MySeat: me, IsMyTurn: me == g.cur && g.phase != PhaseDone,
		Phase: g.phase, Turn: g.cur, Options: g.opts, Cards: g.cards,
		Market: viewPairs(g.market[:]), Tiles: len(g.stack), Bag: g.bag,
		Scenario: g.opts.Scenario, Log: g.log,
		Rounds: Turns,
	}
	if g.opts.Fast {
		s.Rounds = Turns - supplySize
	}
	s.Round = min(s.Rounds, s.Rounds-(g.left+n-1)/n+1)
	if g.phase == PhaseDone {
		s.Turn, s.Finished, s.Standings = none, true, g.Standings()
	} else if !g.wiped {
		s.Triple = g.triple()
	}
	for _, t := range g.keys {
		s.Keys = append(s.Keys, viewTile(t))
	}
	if g.opts.Landmarks {
		for _, cards := range g.offer {
			row := []int{}
			for _, c := range cards {
				row = append(row, int(c))
			}
			s.Offer = append(s.Offer, row)
		}
	}
	scores := g.scores()
	for i, p := range g.players {
		v := PlayerView{
			ID: p.ID, Name: p.Name, IsBot: p.IsBot, Seat: i, Cells: p.land.view(),
			Nature: p.nature, Supply: viewPairs(p.supply), Extra: p.extra,
			Turns: (g.left + (n - 1 - (i-g.cur+n)%n)) / n, Last: p.last, Score: scores[i],
		}
		if g.phase == PhaseKeystone {
			v.Turns = g.left / n
		}
		for h, c := range p.marks {
			v.Marks[h] = int(c)
		}
		v.Goals = g.goals(i, &scores[i])
		s.Players = append(s.Players, v)
	}
	if g.opts.Scenario > 0 {
		s.Target = scenarios[g.opts.Scenario-1].total
	}
	if showTips && s.IsMyTurn {
		s.Tip = g.tip(me)
	}
	return s
}

// goals is how a player stands on the scenario, the total first.
func (g *Game) goals(seat int, score *Score) []GoalView {
	if g.opts.Scenario == 0 {
		return nil
	}
	sc := &scenarios[g.opts.Scenario-1]
	out := []GoalView{{"총점 " + strconv.Itoa(sc.total) + "점 이상", score.Total >= sc.total}}
	for _, o := range sc.goals {
		out = append(out, GoalView{o.text(), o.met(g.players[seat].land, &g.cards, score)})
	}
	return out
}

// Stats implements game.StatsProvider.
func (g *Game) Stats() []game.Stat {
	lines := game.Stat{Kind: game.StatLines, Title: "점수 흐름", XName: "차례", Unit: "점"}
	for i := range g.players[0].history {
		lines.Labels = append(lines.Labels, strconv.Itoa(i+1))
	}
	table := game.Stat{Kind: game.StatTable, Title: "점수 내역", Labels: []string{"플레이어"},
		Note: "지형 점수에는 가장 긴 지형 보너스가 들어 있습니다."}
	table.Labels = append(table.Labels, animalNames[:]...)
	table.Labels = append(table.Labels, habitatNames[:]...)
	if g.opts.Landmarks {
		table.Labels = append(table.Labels, "명소")
	}
	table.Labels = append(table.Labels, "눈꽃", "합계")
	for i, s := range g.scores() {
		p := g.players[i]
		lines.Series = append(lines.Series, game.StatSeries{Name: p.Name, Values: game.Floats(p.history)})
		row := []string{p.Name}
		for _, v := range s.Animals {
			row = append(row, strconv.Itoa(v))
		}
		marks := 0
		for h, v := range s.Habitats {
			row = append(row, strconv.Itoa(v+s.Bonus[h]))
			marks += s.Marks[h]
		}
		if g.opts.Landmarks {
			row = append(row, strconv.Itoa(marks))
		}
		table.Rows = append(table.Rows, append(row, strconv.Itoa(s.Nature), strconv.Itoa(s.Total)))
	}
	return []game.Stat{lines, table}
}
