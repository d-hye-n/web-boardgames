package vegas

import mrand "math/rand"

// The dice on the table and in the hands. A table is a plain value: the bots
// copy it freely to play rounds out, with the same rules as the real game.

const (
	// Slot is the seventh casino's index: it takes any number, but every
	// number only once.
	Slot    = Faces
	casinos = Faces + 1
)

// pile is one player's (or the neutral) dice on a casino.
type pile struct {
	Count int8 // dice, the biggie included
	Big   bool // the biggie is among them
}

func (p pile) power() int {
	if p.Big {
		return int(p.Count) + 1
	}
	return int(p.Count)
}

// slotRow is the dice of one number on the slot machine: one player's, and the
// white ones placed with them.
type slotRow struct {
	Seat  int8
	Own   pile
	White int8
}

type hand struct {
	Reg, White, Kick int8
	Big              bool
}

func (h hand) dice() int {
	n := int(h.Reg + h.White + h.Kick)
	if h.Big {
		n++
	}
	return n
}

// roll is the dice just rolled, by face (index 0 = face 1).
type roll struct {
	Reg, White, Kick [Faces]int8
	Big              int8 // face of the biggie, 0 = not rolled
}

func (r *roll) count(face int) int {
	n := int(r.Reg[face-1] + r.White[face-1] + r.Kick[face-1])
	if int(r.Big) == face {
		n++
	}
	return n
}

func (r *roll) total() (n int) {
	for f := 1; f <= Faces; f++ {
		n += r.count(f)
	}
	return n
}

type table struct {
	n       int
	turn    int
	hasSlot bool
	hand    [MaxPlayers]hand
	at      [Faces][MaxPlayers + 1]pile
	slot    [Faces]slotRow
	notes   [casinos][]int // biggest first; shared between copies, so never changed in place
}

// target is a die a kicker can knock out. Face matters on the slot only.
type target struct {
	Seat int
	Big  bool
	Face int
}

func (t *table) throw(rng *mrand.Rand) (r roll) {
	h := t.hand[t.turn]
	for i := int8(0); i < h.Reg; i++ {
		r.Reg[rng.Intn(Faces)]++
	}
	for i := int8(0); i < h.White; i++ {
		r.White[rng.Intn(Faces)]++
	}
	for i := int8(0); i < h.Kick; i++ {
		r.Kick[rng.Intn(Faces)]++
	}
	if h.Big {
		r.Big = int8(1 + rng.Intn(Faces))
	}
	return r
}

// slotTakes reports whether the number is still free on the slot machine.
func (t *table) slotTakes(face int) bool {
	return t.hasSlot && t.slot[face-1].Own.Count == 0 && t.slot[face-1].White == 0
}

// put moves the rolled dice of one face from the hand to casino c. On the slot
// they show the number `as`. It returns how many kickers came along: those are
// out for the round, and each knocks out one die next.
func (t *table) put(r *roll, face, c, as int) (kicks int) {
	f, me := face-1, t.turn
	own, white := pile{Count: r.Reg[f]}, r.White[f]
	kicks = int(r.Kick[f])
	h := &t.hand[me]
	h.Reg -= own.Count
	h.White -= white
	h.Kick -= int8(kicks)
	if int(r.Big) == face {
		h.Big, r.Big = false, 0
		own.Count++
		own.Big = true
	}
	r.Reg[f], r.White[f], r.Kick[f] = 0, 0, 0
	if c == Slot {
		row := &t.slot[as-1]
		row.Seat = int8(me)
		row.Own.Count += own.Count
		row.Own.Big = row.Own.Big || own.Big
		row.White += white
		return kicks
	}
	p := &t.at[c][me]
	p.Count += own.Count
	p.Big = p.Big || own.Big
	t.at[c][Neutral].Count += white
	return kicks
}

// targets appends the dice on casino c that a kicker could knock out.
func (t *table) targets(c int, out []target) []target {
	add := func(seat int, p pile, face int) {
		if p.Big {
			out = append(out, target{seat, true, face})
			p.Count--
		}
		if p.Count > 0 {
			out = append(out, target{seat, false, face})
		}
	}
	if c == Slot {
		for f, row := range t.slot {
			add(int(row.Seat), row.Own, f+1)
			add(Neutral, pile{Count: row.White}, f+1)
		}
		return out
	}
	for k, p := range t.at[c] {
		add(k, p, 0)
	}
	return out
}

// remove takes one die off casino c and hands it back to its owner. A white
// die has none, so it is out for the round.
func (t *table) remove(c int, x target) {
	p := &pile{}
	switch {
	case c != Slot:
		p = &t.at[c][x.Seat]
	case x.Seat == Neutral:
		t.slot[x.Face-1].White--
		return
	default:
		p = &t.slot[x.Face-1].Own
	}
	p.Count--
	if x.Big {
		p.Big = false
	}
	if x.Seat == Neutral {
		return
	}
	if x.Big {
		t.hand[x.Seat].Big = true
	} else {
		t.hand[x.Seat].Reg++
	}
}

// next passes the turn; false when all dice are down.
func (t *table) next() bool {
	for i := 1; i <= t.n; i++ {
		if k := (t.turn + i) % t.n; t.hand[k].dice() > 0 {
			t.turn = k
			return true
		}
	}
	return false
}

type keys [MaxPlayers + 1]int

// strength ranks the piles on casino c: 0 is no dice, equal numbers are a tie.
// On the slot equal dice counts are settled by the sum and then by the highest
// die, so only a white pile rolled together with its twin can still tie.
func (t *table) strength(c int) (k keys) {
	if c != Slot {
		for i, p := range t.at[c] {
			k[i] = p.power()
		}
		return k
	}
	var hi keys
	add := func(seat, face, power int) {
		if power > 0 {
			k[seat] += power*10000 + face*power*10
			hi[seat] = face
		}
	}
	for f, row := range t.slot {
		add(int(row.Seat), f+1, row.Own.power())
		add(Neutral, f+1, int(row.White))
	}
	for i := range k {
		k[i] += hi[i]
	}
	return k
}

// share hands out notes by strength: ties are out, one note each.
func share(notes []int, k keys) (won keys) {
	for i := 0; i < len(notes); {
		best, who, tied := 0, -1, false
		for s, p := range k {
			if p > best {
				best, who, tied = p, s, false
			} else if p == best && p > 0 {
				tied = true
			}
		}
		if who < 0 {
			break
		}
		if !tied {
			won[who] = notes[i]
			k[who] = 0
			i++
			continue
		}
		for s, p := range k {
			if p == best {
				k[s] = 0
			}
		}
	}
	return won
}

func (t *table) pay(c int) keys { return share(t.notes[c], t.strength(c)) }

// breakTie lets one seat win its tie; the others in it stay out.
func breakTie(k keys, seat int) keys {
	for s := range k {
		if s != seat && k[s] == k[seat] {
			k[s] = 0
		}
	}
	return k
}
