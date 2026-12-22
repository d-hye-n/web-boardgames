package vegas

import (
	"encoding/json"
	mrand "math/rand"

	"webboardgames/internal/game"
)

// Hard bots play the rest of the round out many times for every face they
// could place (all players following a quick greedy rule) and keep the face
// with the best average. Easy bots use the greedy rule itself with noise.

// hardSims is how many playouts each candidate face gets. 300 plays barely
// better than 80 and takes four times as long (80: at most ~5 ms a move).
const hardSims = 80

// easyNoise is the random swing (in $10,000) added to an easy bot's values.
const easyNoise = 2.0

// sim is the part of a round that playouts change; copying it is cheap.
type sim struct {
	n     int
	turn  int
	reg   [MaxPlayers]int8
	white [MaxPlayers]int8
	big   [MaxPlayers]bool
	power [Faces][MaxPlayers + 1]int8
	notes *[Faces][]int
}

func (g *Game) sim(notes *[Faces][]int) sim {
	s := sim{n: len(g.players), turn: g.turn, notes: notes}
	for i, p := range g.players {
		s.reg[i], s.white[i], s.big[i] = int8(p.Reg), int8(p.White), p.Big
	}
	for c := range g.casinos {
		notes[c] = g.casinos[c].Notes
		for k, d := range g.casinos[c].Dice {
			s.power[c][k] = int8(d.power())
		}
	}
	return s
}

// pay is what each pile would win at a casino right now (settle, but fast).
func (s *sim) pay(c int) (won [MaxPlayers + 1]int) {
	notes := s.notes[c]
	left := s.power[c]
	for i := 0; i < len(notes); {
		best, who, tied := int8(0), -1, false
		for k, p := range left {
			if p > best {
				best, who, tied = p, k, false
			} else if p == best && p > 0 {
				tied = true
			}
		}
		if who < 0 {
			break
		}
		if !tied {
			won[who] = notes[i]
			left[who] = 0
			i++
			continue
		}
		for k, p := range left {
			if p == best {
				left[k] = 0
			}
		}
	}
	return won
}

func (s *sim) throw(rng *mrand.Rand) (r roll) {
	for i := int8(0); i < s.reg[s.turn]; i++ {
		r.Reg[rng.Intn(Faces)]++
	}
	for i := int8(0); i < s.white[s.turn]; i++ {
		r.White[rng.Intn(Faces)]++
	}
	if s.big[s.turn] {
		r.Big = 1 + rng.Intn(Faces)
	}
	return r
}

func (s *sim) place(r *roll, face int) {
	c, me := face-1, s.turn
	s.reg[me] -= int8(r.Reg[c])
	s.white[me] -= int8(r.White[c])
	s.power[c][me] += int8(r.Reg[c])
	s.power[c][Neutral] += int8(r.White[c])
	if r.Big == face {
		s.big[me] = false
		s.power[c][me] += 2
	}
}

// next passes the turn; false when all dice are down.
func (s *sim) next() bool {
	for i := 1; i <= s.n; i++ {
		t := (s.turn + i) % s.n
		if s.reg[t] > 0 || s.white[t] > 0 || s.big[t] {
			s.turn = t
			return true
		}
	}
	return false
}

// greedy picks the face that helps most if the round ended now: my gain,
// minus some of what the others gain, minus a little for every die spent.
func (s *sim) greedy(r *roll, rng *mrand.Rand, noise float64) int {
	best, bestV := 0, 0.0
	for face := 1; face <= Faces; face++ {
		k := r.count(face)
		if k == 0 {
			continue
		}
		c := face - 1
		before := s.pay(c)
		saved := s.power[c]
		s.power[c][s.turn] += int8(r.Reg[c])
		s.power[c][Neutral] += int8(r.White[c])
		if r.Big == face {
			s.power[c][s.turn] += 2
		}
		after := s.pay(c)
		s.power[c] = saved
		v := noise*rng.Float64() - 0.4*float64(k)
		for i := 0; i < s.n; i++ {
			d := float64(after[i] - before[i])
			if i == s.turn {
				v += d
			} else {
				v -= d / float64(s.n)
			}
		}
		if best == 0 || v > bestV {
			best, bestV = face, v
		}
	}
	return best
}

// optionValue is a face's outlook for the player who rolled.
type optionValue struct {
	Face  int
	Money float64 // expected winnings this round, in $10,000
	Value float64 // what the bot maximises
}

// evaluate plays the round out sims times for every face on the table.
func (g *Game) evaluate(sims int, rng *mrand.Rand) []optionValue {
	var notes [Faces][]int
	base := g.sim(&notes)
	me := g.turn
	last := g.round == Rounds
	var bank [MaxPlayers]int
	for i, p := range g.players {
		bank[i] = p.money()
	}
	var out []optionValue
	for face := 1; face <= Faces; face++ {
		if g.rolled.count(face) == 0 {
			continue
		}
		o := optionValue{Face: face}
		for i := 0; i < sims; i++ {
			s := base
			s.place(&g.rolled, face)
			for s.next() {
				r := s.throw(rng)
				s.place(&r, s.greedy(&r, rng, 1))
			}
			var won [MaxPlayers]int
			for c := range notes {
				p := s.pay(c)
				for k := range won {
					won[k] += p[k]
				}
			}
			others, top := 0, 0
			for k := 0; k < s.n; k++ {
				if k != me {
					others += won[k]
					top = max(top, bank[k]+won[k])
				}
			}
			o.Money += float64(won[me])
			v := float64(won[me]) - float64(others)/float64(s.n-1)
			if last { // only winning the game matters now
				v *= 0.02
				if mine := bank[me] + won[me]; mine > top {
					v += 10
				} else if mine == top {
					v += 5
				}
			}
			o.Value += v
		}
		o.Money /= float64(sims)
		o.Value /= float64(sims)
		out = append(out, o)
	}
	return out
}

func bestOf(opts []optionValue) int {
	best := 0
	for i := range opts {
		if opts[i].Value > opts[best].Value {
			best = i
		}
	}
	return opts[best].Face
}

// choose picks a face for the dice on the table.
func (g *Game) choose(seat int) int {
	if g.players[seat].Hard {
		return bestOf(g.evaluate(hardSims, g.rng))
	}
	var notes [Faces][]int
	s := g.sim(&notes)
	return s.greedy(&g.rolled, g.rng, easyNoise)
}

// BotAction implements game.Game.
func (g *Game) BotAction(playerID string) (game.Action, bool) {
	s := g.seatOf(playerID)
	if s < 0 || !g.playing() || s != g.turn {
		return game.Action{}, false
	}
	if g.phase == PhaseRoll {
		return game.Action{Type: "roll"}, true
	}
	b, _ := json.Marshal(map[string]int{"casino": g.choose(s)})
	return game.Action{Type: "place", Payload: b}, true
}
