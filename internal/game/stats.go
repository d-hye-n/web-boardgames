package game

// Stat is one chart or table shown when players look back over a finished
// match. The browser draws any game's stats the same way, so an engine only
// supplies numbers.
type Stat struct {
	Kind   string       `json:"kind"` // StatBars, StatLines or StatTable
	Title  string       `json:"title"`
	Note   string       `json:"note,omitempty"`
	Unit   string       `json:"unit,omitempty"`   // written after a value, e.g. "점"
	XName  string       `json:"xName,omitempty"`  // what a label counts, e.g. "라운드"
	Labels []string     `json:"labels,omitempty"` // x axis, or the table's column heads
	Series []StatSeries `json:"series,omitempty"` // bars: the first one; lines: one per player, by seat
	Expect []float64    `json:"expect,omitempty"` // bars: the average luck, drawn as a mark
	Rows   [][]string   `json:"rows,omitempty"`   // table
}

// StatSeries is one line, or the bars.
type StatSeries struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
}

const (
	StatBars  = "bars"
	StatLines = "lines"
	StatTable = "table"
)

// StatsProvider is optionally implemented to show numbers in the review. The
// room asks only after the match, so hidden information may be used.
type StatsProvider interface {
	Stats() []Stat
}

// Floats converts counts for a StatSeries.
func Floats(xs []int) []float64 {
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = float64(x)
	}
	return out
}
