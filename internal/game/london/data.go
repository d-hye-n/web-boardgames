package london

import "math/bits"

// ---------- industries ----------

// Industry kinds. The first three make goods that are sold in the ports, the
// others make what everyone builds with.
const (
	Cotton  = iota // 방직소
	Brass          // 공장
	Pottery        // 가마
	Coal           // 석탄장
	Iron           // 제철소
	Brewery        // 양조장
	numKinds
)

var kindKeys = [numKinds]string{"cotton", "brass", "pottery", "coal", "iron", "brewery"}
var kindLabel = [numKinds]string{"방직소", "공장", "가마", "석탄장", "제철소", "양조장"}

// kindObj carries the object particle, for the log.
var kindObj = [numKinds]string{"방직소를", "공장을", "가마를", "석탄장을", "제철소를", "양조장을"}

func kindOf(key string) int8 {
	for i, k := range kindKeys {
		if k == key {
			return int8(i)
		}
	}
	return -1
}

func isGoods(kind int8) bool { return kind <= Pottery }

// spec is one industry tile on a player's mat.
type spec struct {
	Level  int8
	Money  int8
	Coal   int8 // to build
	Iron   int8 // to build
	Beer   int8 // to sell
	VP     int8
	Income int8 // spaces on the income track
	Link   int8 // points it gives every road beside it
	Cubes  int8 // coal or iron it starts with
	Boat   bool // boat era only
	Rail   bool // rail era only
	Fixed  bool // cannot be developed away
}

// mat[kind] is the pile a player builds from, first tile first.
var mat = func() [numKinds][]spec {
	many := func(n int, s spec) []spec {
		out := make([]spec, n)
		for i := range out {
			out[i] = s
		}
		return out
	}
	join := func(piles ...[]spec) []spec {
		var out []spec
		for _, p := range piles {
			out = append(out, p...)
		}
		return out
	}
	return [numKinds][]spec{
		Cotton: join(
			many(3, spec{Level: 1, Money: 12, Beer: 1, VP: 5, Income: 5, Link: 1, Boat: true}),
			many(2, spec{Level: 2, Money: 14, Coal: 1, Beer: 1, VP: 5, Income: 4, Link: 2}),
			many(3, spec{Level: 3, Money: 16, Coal: 1, Iron: 1, Beer: 1, VP: 9, Income: 3, Link: 1}),
			many(3, spec{Level: 4, Money: 18, Coal: 1, Iron: 1, Beer: 1, VP: 12, Income: 2, Link: 1}),
		),
		Brass: join(
			many(1, spec{Level: 1, Money: 8, Coal: 1, Beer: 1, VP: 3, Income: 5, Link: 2, Boat: true}),
			many(2, spec{Level: 2, Money: 10, Iron: 1, Beer: 1, VP: 5, Income: 1, Link: 1}),
			many(1, spec{Level: 3, Money: 12, Coal: 2, VP: 4, Income: 4}),
			many(1, spec{Level: 4, Money: 8, Iron: 1, Beer: 1, VP: 3, Income: 6, Link: 1}),
			many(2, spec{Level: 5, Money: 16, Coal: 1, Beer: 2, VP: 8, Income: 2, Link: 2}),
			many(1, spec{Level: 6, Money: 20, Beer: 1, VP: 7, Income: 6, Link: 1}),
			many(1, spec{Level: 7, Money: 16, Coal: 1, Iron: 1, VP: 9, Income: 4}),
			many(2, spec{Level: 8, Money: 20, Iron: 2, Beer: 1, VP: 11, Income: 1, Link: 1}),
		),
		Pottery: join(
			many(1, spec{Level: 1, Money: 17, Iron: 1, Beer: 1, VP: 10, Income: 5, Link: 1, Fixed: true}),
			many(1, spec{Level: 2, Coal: 1, Beer: 1, VP: 1, Income: 1, Link: 1}),
			many(1, spec{Level: 3, Money: 22, Coal: 2, Beer: 2, VP: 11, Income: 5, Link: 1, Fixed: true}),
			many(1, spec{Level: 4, Coal: 1, Beer: 1, VP: 1, Income: 1, Link: 1}),
			many(1, spec{Level: 5, Money: 24, Coal: 2, Beer: 2, VP: 20, Income: 5, Link: 1, Rail: true}),
		),
		Coal: join(
			many(1, spec{Level: 1, Money: 5, VP: 1, Income: 4, Link: 2, Cubes: 2, Boat: true}),
			many(2, spec{Level: 2, Money: 7, VP: 2, Income: 7, Link: 1, Cubes: 3}),
			many(2, spec{Level: 3, Money: 8, Iron: 1, VP: 3, Income: 6, Link: 1, Cubes: 4}),
			many(2, spec{Level: 4, Money: 10, Iron: 1, VP: 4, Income: 5, Link: 1, Cubes: 5}),
		),
		Iron: join(
			many(1, spec{Level: 1, Money: 5, Coal: 1, VP: 3, Income: 3, Link: 1, Cubes: 4, Boat: true}),
			many(1, spec{Level: 2, Money: 7, Coal: 1, VP: 5, Income: 3, Link: 1, Cubes: 4}),
			many(1, spec{Level: 3, Money: 9, Coal: 1, VP: 7, Income: 2, Link: 1, Cubes: 5}),
			many(1, spec{Level: 4, Money: 12, Coal: 1, VP: 9, Income: 1, Link: 1, Cubes: 6}),
		),
		// A brewery's jars depend on the era it is built in, not on its level.
		Brewery: join(
			many(2, spec{Level: 1, Money: 5, Iron: 1, VP: 4, Income: 4, Link: 2, Boat: true}),
			many(2, spec{Level: 2, Money: 7, Iron: 1, VP: 5, Income: 5, Link: 2}),
			many(2, spec{Level: 3, Money: 9, Iron: 1, VP: 7, Income: 5, Link: 2}),
			many(1, spec{Level: 4, Money: 9, Iron: 1, VP: 10, Income: 5, Link: 2, Rail: true}),
		),
	}
}()

// ---------- places ----------

// Nodes 0-19 are towns, 20-21 the two country breweries, 22-26 the ports.
const (
	Clapham = iota
	Lambeth
	Camberwell
	Lewisham
	Deptford
	Peckham
	Greenwich
	Bermondsey
	Limehouse
	Southwark
	Whitechapel
	Bow
	Stratford
	Shoreditch
	Hackney
	Islington
	City
	Kensington
	Westminster
	Marylebone
	Poplar // country brewery beside Limehouse
	Hoxton // country brewery on the Islington-Hackney road
	Tottenham
	Camden
	Paddington
	Woolwich
	Battersea

	numNodes = 27
	numTowns = 20
	firstInn = Poplar
	firstPrt = Tottenham
	numPorts = 5
)

// Regions: the colour of a town's name, and of its cards.
const (
	regSouth = "south" // 4 players only
	regOuter = "outer" // from 3 players
	regRiver = "river"
	regNorth = "north"
	regWest  = "west"
)

type nodeDef struct {
	Key    string
	Name   string
	Region string
	Slots  []uint8 // which kinds each space takes, as a bit set
}

func kindSet(kinds ...int) uint8 {
	var m uint8
	for _, k := range kinds {
		m |= 1 << k
	}
	return m
}

var nodes = [numNodes]nodeDef{
	Clapham:     {"clapham", "클래펌", regSouth, []uint8{kindSet(Cotton, Brass), kindSet(Coal), kindSet(Pottery)}},
	Lambeth:     {"lambeth", "램버스", regSouth, []uint8{kindSet(Cotton, Brewery), kindSet(Cotton, Brass), kindSet(Iron)}},
	Camberwell:  {"camberwell", "캠버웰", regOuter, []uint8{kindSet(Cotton, Brass), kindSet(Cotton, Coal)}},
	Lewisham:    {"lewisham", "루이셤", regOuter, []uint8{kindSet(Cotton, Brass), kindSet(Pottery, Iron), kindSet(Brass)}},
	Deptford:    {"deptford", "뎁퍼드", regOuter, []uint8{kindSet(Cotton, Brewery), kindSet(Brass, Coal)}},
	Peckham:     {"peckham", "페컴", regOuter, []uint8{kindSet(Brass, Brewery), kindSet(Cotton, Brewery)}},
	Greenwich:   {"greenwich", "그리니치", regRiver, []uint8{kindSet(Brass, Brewery), kindSet(Pottery)}},
	Bermondsey:  {"bermondsey", "버몬지", regRiver, []uint8{kindSet(Brass, Coal), kindSet(Brewery)}},
	Limehouse:   {"limehouse", "라임하우스", regRiver, []uint8{kindSet(Brass, Coal), kindSet(Coal)}},
	Southwark:   {"southwark", "서더크", regRiver, []uint8{kindSet(Cotton, Coal), kindSet(Cotton, Coal)}},
	Whitechapel: {"whitechapel", "화이트채플", regRiver, []uint8{kindSet(Iron, Brass), kindSet(Brass, Brewery)}},
	Bow:         {"bow", "보우", regNorth, []uint8{kindSet(Brass), kindSet(Brass, Coal)}},
	Stratford:   {"stratford", "스트랫퍼드", regNorth, []uint8{kindSet(Iron, Brewery), kindSet(Iron), kindSet(Coal)}},
	Shoreditch:  {"shoreditch", "쇼디치", regNorth, []uint8{kindSet(Coal), kindSet(Iron)}},
	Hackney:     {"hackney", "해크니", regNorth, []uint8{kindSet(Cotton, Coal), kindSet(Cotton)}},
	Islington:   {"islington", "이즐링턴", regNorth, []uint8{kindSet(Cotton), kindSet(Cotton)}},
	City:        {"city", "시티", regWest, []uint8{kindSet(Cotton, Brass), kindSet(Brass), kindSet(Iron), kindSet(Brass)}},
	Kensington:  {"kensington", "켄싱턴", regWest, []uint8{kindSet(Pottery), kindSet(Brass, Coal), kindSet(Iron, Brass)}},
	Westminster: {"westminster", "웨스트민스터", regWest, []uint8{kindSet(Brass, Brewery), kindSet(Cotton, Coal)}},
	Marylebone:  {"marylebone", "메릴본", regWest, []uint8{kindSet(Brass, Coal), kindSet(Iron)}},

	Poplar: {"poplar", "포플러 양조장", "inn", []uint8{kindSet(Brewery)}},
	Hoxton: {"hoxton", "혹스턴 양조장", "inn", []uint8{kindSet(Brewery)}},

	Tottenham:  {Key: "tottenham", Name: "토트넘", Region: "port"},
	Camden:     {Key: "camden", Name: "캠던", Region: "port"},
	Paddington: {Key: "paddington", Name: "패딩턴", Region: "port"},
	Woolwich:   {Key: "woolwich", Name: "울리치", Region: "port"},
	Battersea:  {Key: "battersea", Name: "배터시", Region: "port"},
}

// slotDef is one building space. slotsOf lists them by node.
type slotDef struct {
	Node int8
	Set  uint8
}

const numSlots = 49

var (
	slotDefs [numSlots]slotDef
	slotsOf  [numNodes][]int8
)

func (d slotDef) takes(kind int8) bool { return d.Set&(1<<kind) != 0 }
func (d slotDef) single() bool         { return bits.OnesCount8(d.Set) == 1 }

// linkDef is a road that can be built: by boat, by rail, or both. Nodes is
// the set of places it joins; one of the roads joins three.
type linkDef struct {
	Nodes      uint32
	Ends       []int8
	Boat, Rail bool
}

const numLinks = 39

func road(boat, rail bool, ends ...int8) linkDef {
	d := linkDef{Ends: ends, Boat: boat, Rail: rail}
	for _, n := range ends {
		d.Nodes |= 1 << n
	}
	return d
}

var linkDefs = [numLinks]linkDef{
	road(true, true, Clapham, Lambeth),
	road(false, true, Clapham, Camberwell),
	road(true, true, City, Kensington),
	road(true, true, City, Shoreditch),
	road(false, true, City, Westminster),
	road(true, true, City, Paddington),
	road(false, true, City, Marylebone),
	road(true, true, City, Southwark),
	road(true, true, City, Whitechapel),
	road(true, true, City, Islington),
	road(false, true, Bermondsey, Limehouse),
	road(true, true, Bermondsey, Lambeth),
	road(true, true, Bermondsey, Deptford),
	road(true, true, Bermondsey, Southwark),
	road(true, false, Bermondsey, Whitechapel),
	road(true, true, Limehouse, Greenwich),
	road(true, true, Limehouse, Poplar),
	road(true, true, Limehouse, Whitechapel),
	road(true, true, Limehouse, Bow),
	road(true, true, Stratford, Hackney),
	road(true, true, Stratford, Tottenham),
	road(true, true, Stratford, Bow),
	road(false, true, Kensington, Westminster),
	road(true, true, Lambeth, Battersea),
	road(false, true, Lambeth, Peckham),
	road(true, true, Shoreditch, Hackney),
	road(true, true, Shoreditch, Bow),
	road(true, true, Camden, Marylebone),
	road(true, true, Camden, Islington),
	road(true, true, Hackney, Islington, Hoxton),
	road(true, true, Camberwell, Lewisham),
	road(true, true, Westminster, Southwark),
	road(true, true, Marylebone, Paddington),
	road(true, true, Greenwich, Deptford),
	road(true, true, Lewisham, Deptford),
	road(true, true, Lewisham, Woolwich),
	road(false, true, Deptford, Peckham),
	road(false, true, Southwark, Whitechapel),
	road(true, true, Whitechapel, Bow),
}

// linkNodes is linkDefs[i].Nodes, packed for the search for connections.
var linkNodes = func() (out [numLinks]uint32) {
	for i, d := range linkDefs {
		out[i] = d.Nodes
	}
	return out
}()

func (d linkDef) allowed(rail bool) bool {
	if rail {
		return d.Rail
	}
	return d.Boat
}

const (
	portNodes uint32 = 1<<Tottenham | 1<<Camden | 1<<Paddington | 1<<Woolwich | 1<<Battersea
	portIcons        = 2 // every port is worth this much to a road beside it
)

func init() {
	i := int8(0)
	for n, d := range nodes {
		for _, set := range d.Slots {
			slotDefs[i] = slotDef{Node: int8(n), Set: set}
			slotsOf[n] = append(slotsOf[n], i)
			i++
		}
	}
	if i != numSlots {
		panic("london: wrong number of building spaces")
	}
}

// ---------- ports ----------

// A port pays this to whoever sells there and drinks the port's own jar.
const (
	giftVP = iota
	giftIncome
	giftMoney
	giftDevelop
)

type portDef struct {
	Node       int8
	Spaces     int
	MinPlayers int
	Gift, N    int
}

var ports = [numPorts]portDef{
	{Tottenham, 1, 2, giftVP, 4},
	{Camden, 2, 2, giftDevelop, 1},
	{Paddington, 2, 2, giftIncome, 2},
	{Woolwich, 2, 3, giftMoney, 5},
	{Battersea, 2, 4, giftVP, 3},
}

func portOf(node int8) portDef { return ports[node-firstPrt] }

const anyGoods = 1<<Cotton | 1<<Brass | 1<<Pottery

// buyerTiles are shuffled onto the ports' spaces; 0 is a space nobody buys at.
func buyerTiles(players int) []uint8 {
	out := []uint8{0, 0, anyGoods, 1 << Cotton, 1 << Brass}
	if players >= 3 {
		out = append(out, 1<<Pottery, 0)
	}
	if players >= 4 {
		out = append(out, 1<<Cotton, 1<<Brass)
	}
	return out
}

// ---------- cards ----------

// Card codes: 0-19 are the towns, then the industries, then the two wild
// cards. Cards with the same code are interchangeable.
const (
	cardIron = numTowns + iota
	cardCoal
	cardPottery
	cardBrewery
	cardGoods // 방직소 또는 공장
	cardAnyTown
	cardAnyKind
	numCards
)

func isWild(c int8) bool { return c >= cardAnyTown }

// cardKinds is what an industry card builds; 0 for town cards.
func cardKinds(c int8) uint8 {
	switch c {
	case cardIron:
		return 1 << Iron
	case cardCoal:
		return 1 << Coal
	case cardPottery:
		return 1 << Pottery
	case cardBrewery:
		return 1 << Brewery
	case cardGoods:
		return 1<<Cotton | 1<<Brass
	case cardAnyKind:
		return 1<<numKinds - 1
	}
	return 0
}

func cardLabel(c int8) string {
	switch c {
	case cardIron:
		return "제철소"
	case cardCoal:
		return "석탄장"
	case cardPottery:
		return "가마"
	case cardBrewery:
		return "양조장"
	case cardGoods:
		return "방직소·공장"
	case cardAnyTown:
		return "어느 동네든"
	case cardAnyKind:
		return "어느 건물이든"
	}
	return nodes[c].Name
}

// buildDeck lists the cards for a player count: 40, 54 or 64.
func buildDeck(players int) []int8 {
	n := [numCards]int{
		Greenwich: 2, Bermondsey: 2, Limehouse: 2, Southwark: 1, Whitechapel: 1,
		Stratford: 3, Shoreditch: 2, Hackney: 2, Bow: 2, Islington: 2,
		City: 3, Kensington: 3, Westminster: 1, Marylebone: 1,
		cardIron: 4, cardCoal: 2, cardPottery: 2, cardBrewery: 5,
	}
	if players >= 3 {
		n[Camberwell], n[Lewisham], n[Deptford], n[Peckham] = 2, 3, 2, 1
		n[cardGoods] = 6
	}
	if players >= 4 {
		n[Clapham], n[Lambeth], n[Peckham] = 2, 3, 2
		n[cardCoal], n[cardPottery], n[cardGoods] = 3, 3, 8
	}
	var out []int8
	for c, k := range n {
		for ; k > 0; k-- {
			out = append(out, int8(c))
		}
	}
	return out
}

// ---------- income track and markets ----------

const (
	incomeStart = 10
	incomeTop   = 99
)

// incomeLevel is the money a space on the income track pays each round.
func incomeLevel(space int) int {
	switch {
	case space <= 10:
		return space - 10
	case space <= 30:
		return (space - 9) / 2
	case space <= 60:
		return 10 + (space-28)/3
	case space <= 96:
		return 20 + (space-57)/4
	}
	return 30
}

// topSpace is the highest space of a level.
func topSpace(level int) int {
	switch {
	case level <= 0:
		return level + 10
	case level <= 10:
		return 10 + 2*level
	case level <= 20:
		return 30 + 3*(level-10)
	case level <= 29:
		return 60 + 4*(level-20)
	}
	return incomeTop
}

// Markets hold two cubes at each price, 1 upwards; the dearest spaces fill
// first. An empty market still sells, one above its top price.
const (
	coalSpaces = 14
	ironSpaces = 10
	coalStart  = 13
	ironStart  = 8
)

// buyPrice is the next cube's price in a market of size spaces holding n.
func buyPrice(spaces, n int) int { return (spaces-n)/2 + 1 }

// sellPrice is what the next cube put into the market earns; 0 if it is full.
func sellPrice(spaces, n int) int {
	if n >= spaces {
		return 0
	}
	return (spaces-n-1)/2 + 1
}
