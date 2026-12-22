package island

import "testing"

// The bot used to ask the bank for two of a resource with only one left; the
// refused move then froze its turn.
func TestBotPlentyNeedsTwoInTheBank(t *testing.T) {
	for left := 1; left <= 2; left++ {
		g := newTestGame(t, 3, 5)
		for g.isSetup() {
			botStep(t, g, g.players[g.turn].ID)
		}
		p := g.cur()
		g.phase = PhaseMain
		g.turnNo = 10
		g.offeredTurn = g.turnNo
		p.Dev = []DevCard{{Kind: DevPlenty, BoughtTurn: 1}}
		p.Res = costCity
		p.Res[Ore]--
		g.bank[Ore] = left
		a, ok := g.BotAction(p.ID)
		if !ok {
			t.Fatal("bot has no move")
		}
		if got := a.Type == "play_dev"; got != (left == 2) {
			t.Errorf("%d ore in the bank: bot chose %s %s", left, a.Type, a.Payload)
		}
		if _, err := g.ApplyAction(p.ID, a); err != nil {
			t.Errorf("%d ore in the bank: bot move refused: %v", left, err)
		}
	}
}
