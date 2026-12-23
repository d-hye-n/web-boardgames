package seti

import (
	"fmt"
	"slices"
	"strings"
)

// MainView is one of the main actions as the table always shows them: what it
// costs, and what is missing when it cannot be done now.
type MainView struct {
	Key  string `json:"key"`
	Cost string `json:"cost"`
	Why  string `json:"why,omitempty"` // empty: one of the options does it
}

// mains lists the main actions in a fixed order. acts are the options the
// player has now, so a tile is never open without an option behind it.
func (g *Game) mains(p int, acts []opt) []MainView {
	me := &g.P[p]
	short := func(cr, en int) string {
		var miss []string
		if me.Cr < cr {
			miss = append(miss, fmt.Sprintf("[cr]%d", cr-me.Cr))
		}
		if me.En < en {
			miss = append(miss, fmt.Sprintf("[en]%d", en-me.En))
		}
		if miss == nil {
			return ""
		}
		return strings.Join(miss, " ") + " 부족"
	}
	arrived, landing := false, 3
	for _, at := range me.Probes {
		if pl := g.planetAt(at.R, at.S); pl >= 0 && pl != earth {
			if c := g.landCost(p, pl); !arrived || c < landing {
				landing = c
			}
			arrived = true
		}
	}
	atPlanet := func(lack string) string {
		switch {
		case len(me.Probes) == 0:
			return "탐사선 없음"
		case !arrived:
			return "행성에 가야 함"
		}
		return lack
	}
	launch := short(2, 0)
	if !g.canLaunch(p) {
		launch = "한도까지 발사"
	}
	analyze := short(0, g.analyzeCost(p))
	if me.Top < topSpaces {
		analyze = fmt.Sprintf("데이터 %d/%d칸", me.Top, topSpaces)
	}
	tech := "남은 기술 없음"
	if c := g.techCost(p); me.Pub < c {
		tech = fmt.Sprintf("[pub]%d 부족", c-me.Pub)
	}
	play := "크레딧 부족"
	if len(me.Hand) == 0 {
		play = "손 카드 없음"
	}
	out := []MainView{
		{"launch", "[cr]2", launch},
		{"orbit", "[cr]1 [en]1", atPlanet(short(1, 1))},
		{"land", fmt.Sprintf("[en]%d", landing), atPlanet(short(0, landing))},
		{"scan", "[cr]1 [en]2", short(1, 2)},
		{"analyze", fmt.Sprintf("[en]%d", g.analyzeCost(p)), analyze},
		{"tech", fmt.Sprintf("[pub]%d", g.techCost(p)), tech},
		{"play", "카드 비용", play},
	}
	for i := range out {
		if slices.ContainsFunc(acts, func(o opt) bool { return o.ID == out[i].Key || strings.HasPrefix(o.ID, out[i].Key+":") }) {
			out[i].Why = ""
		}
	}
	return out
}
