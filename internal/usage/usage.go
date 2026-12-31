// Package usage counts how much the site is used: people, matches and what the
// server has to do for them. It keeps no addresses, names or chat, only hashes
// of a random number each browser makes up for itself.
package usage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// maxBrowsers bounds the memory a flood of made-up browsers can take.
	maxBrowsers = 100_000
	maxSamples  = 288 // a day
	sampleEvery = 5 * time.Minute
	saveEvery   = 30 * time.Second
)

// zone is where the players are; days begin at their midnight.
var zone = time.FixedZone("KST", 9*60*60)

// Count is what happened in one game on one day.
type Count struct {
	Started  int `json:"started"`
	Finished int `json:"finished"`
	Alone    int `json:"alone"`   // finished with a single person, bots or not
	Seconds  int `json:"seconds"` // length of the finished matches

	// Length of the finished matches of several people, and how many of them it
	// is known for: older days only have it if nobody played alone.
	TogetherSeconds int `json:"togetherSeconds"`
	TogetherTimed   int `json:"togetherTimed"`
}

// Timing sums up how long something took.
type Timing struct {
	N     int     `json:"n"`
	SumMs float64 `json:"sumMs"`
	MaxMs float64 `json:"maxMs"`
}

func (t *Timing) add(d time.Duration) {
	ms := float64(d.Microseconds()) / 1000
	t.N++
	t.SumMs += ms
	t.MaxMs = max(t.MaxMs, ms)
}

// Day is one day of use.
type Day struct {
	Date     string            `json:"date"`
	Visitors int               `json:"visitors"` // different browsers
	New      int               `json:"new"`      // of these, never seen before
	Players  int               `json:"players"`  // of these, sat down for a match
	Peak     int               `json:"peak"`     // most connections at once
	Games    map[string]*Count `json:"games"`
	Requests Timing            `json:"requests"`
	Bots     Timing            `json:"bots"`
	Errors   int               `json:"errors"` // moves of a bot that the game refused
}

// Sample is the state of the server at one moment.
type Sample struct {
	At     int64   `json:"at"` // unix seconds
	Online int     `json:"online"`
	CPU    float64 `json:"cpu"` // percent of the machine, since the sample before
	MemMB  float64 `json:"memMB"`
}

// browser is what is remembered of a visitor: the last days they came and played.
type browser struct {
	Seen   string `json:"s"`
	Played string `json:"p,omitempty"`
}

// Card is how often a card of a game was seen, taken and won with.
type Card struct {
	Seen   int `json:"seen"`
	Picked int `json:"picked"`
	Won    int `json:"won"`
}

type data struct {
	Since    int64               `json:"since"` // unix seconds
	Starts   int                 `json:"starts"`
	Browsers map[string]*browser `json:"browsers"`
	Players  int                 `json:"players"` // browsers that ever played
	Days     []*Day              `json:"days"`
	Hours    [24]int             `json:"hours"` // matches started, by hour of the day
	Peak     int                 `json:"peak"`
	PeakAt   int64               `json:"peakAt"`
	Samples  []Sample            `json:"samples"`

	Cards map[string]map[string]*Card `json:"cards,omitempty"` // by game and name
}

// Store counts and keeps the counts in a file. A nil Store ignores everything.
type Store struct {
	mu     sync.Mutex
	path   string
	now    func() time.Time
	d      data
	online int
	top    int // most connections since the last sample
	dirty  bool
	booted time.Time
	meter  meter
	stop   chan struct{}
	done   chan struct{}
}

// Open reads the counts in path and keeps them up to date there. Without a
// path they last as long as the program.
func Open(path string) *Store {
	s := &Store{path: path, now: time.Now, stop: make(chan struct{}), done: make(chan struct{})}
	s.load()
	s.booted = s.now()
	if s.d.Since == 0 {
		s.d.Since = s.booted.Unix()
	}
	s.d.Starts++
	s.dirty = true
	s.meter.read()
	go s.loop()
	return s
}

func (s *Store) load() {
	s.d.Browsers = map[string]*browser{}
	if s.path == "" {
		return
	}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil {
		var d data
		if err = json.Unmarshal(raw, &d); err == nil {
			if d.Browsers == nil {
				d.Browsers = map[string]*browser{}
			}
			s.d = d
			s.timeOldMatches()
			return
		}
	}
	// Counting must not keep the games from running. The file is put aside.
	aside := s.path + ".broken-" + s.now().Format("20060102150405")
	log.Printf("usage: %s cannot be read, starting over (old file: %s): %v", s.path, aside, err)
	if err := os.Rename(s.path, aside); err != nil {
		log.Printf("usage: %v", err)
	}
}

// timeOldMatches fills in the time of several people's matches for the days from
// before it was kept. On days when someone played alone as well it is not known.
func (s *Store) timeOldMatches() {
	for _, d := range s.d.Days {
		for _, c := range d.Games {
			if c.Alone == 0 && c.TogetherTimed == 0 {
				c.TogetherSeconds, c.TogetherTimed = c.Seconds, c.Finished
			}
		}
	}
}

func (s *Store) loop() {
	defer close(s.done)
	save, sample := time.NewTicker(saveEvery), time.NewTicker(sampleEvery)
	defer save.Stop()
	defer sample.Stop()
	for {
		select {
		case <-save.C:
			s.save()
		case <-sample.C:
			s.sample()
		case <-s.stop:
			s.save()
			return
		}
	}
}

// Close writes the counts a last time.
func (s *Store) Close() {
	if s == nil {
		return
	}
	close(s.stop)
	<-s.done
}

func (s *Store) save() {
	s.mu.Lock()
	if !s.dirty || s.path == "" {
		s.mu.Unlock()
		return
	}
	raw, err := json.Marshal(&s.d)
	s.dirty = false
	s.mu.Unlock()
	if err == nil {
		err = replace(s.path, raw)
	}
	if err != nil {
		log.Printf("usage: not saved: %v", err)
		s.mu.Lock()
		s.dirty = true
		s.mu.Unlock()
	}
}

// replace swaps a file's content in one step, so a crash leaves the old or
// the new one.
func replace(path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // gone already when all went well
	_, err = f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (s *Store) sample() {
	s.mu.Lock()
	defer s.mu.Unlock()
	cpu := s.meter.read()
	s.d.Samples = append(s.d.Samples, Sample{s.now().Unix(), s.top, cpu, memMB()})
	if n := len(s.d.Samples) - maxSamples; n > 0 {
		s.d.Samples = append([]Sample(nil), s.d.Samples[n:]...)
	}
	s.top = s.online
	s.dirty = true
}

// today is the running day. Every change goes through it, so it marks the
// counts for saving as well.
func (s *Store) today() *Day {
	s.dirty = true
	date := s.now().In(zone).Format(time.DateOnly)
	if n := len(s.d.Days); n > 0 && s.d.Days[n-1].Date >= date {
		return s.d.Days[n-1]
	}
	d := &Day{Date: date, Games: map[string]*Count{}, Peak: s.online}
	s.d.Days = append(s.d.Days, d)
	return d
}

func (d *Day) game(id string) *Count {
	c := d.Games[id]
	if c == nil {
		c = &Count{}
		d.Games[id] = c
	}
	return c
}

// seen counts a browser once a day.
func (s *Store) seen(id string) *browser {
	if len(id) < 8 || len(id) > 64 {
		return nil
	}
	sum := sha256.Sum256([]byte(id))
	key := hex.EncodeToString(sum[:8])
	day := s.today()
	b := s.d.Browsers[key]
	if b == nil {
		if len(s.d.Browsers) >= maxBrowsers {
			return nil
		}
		b = &browser{}
		s.d.Browsers[key] = b
		day.New++
	}
	if b.Seen != day.Date {
		b.Seen = day.Date
		day.Visitors++
	}
	return b
}

// Connect counts a connection from a browser; Disconnect ends it.
func (s *Store) Connect(browserID string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.online++
	s.top = max(s.top, s.online)
	day := s.today()
	day.Peak = max(day.Peak, s.online)
	if s.online > s.d.Peak {
		s.d.Peak, s.d.PeakAt = s.online, s.now().Unix()
	}
	s.seen(browserID)
}

func (s *Store) Disconnect() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.online--
}

// MatchStarted counts a match and the browsers of the people in it.
func (s *Store) MatchStarted(gameID string, browserIDs []string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	day := s.today()
	day.game(gameID).Started++
	s.d.Hours[s.now().In(zone).Hour()]++
	for _, id := range browserIDs {
		b := s.seen(id)
		if b == nil || b.Played == day.Date {
			continue
		}
		if b.Played == "" {
			s.d.Players++
		}
		b.Played = day.Date
		day.Players++
	}
}

// MatchFinished counts a match that was played to the end.
func (s *Store) MatchFinished(gameID string, people int, took time.Duration) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.today().game(gameID)
	c.Finished++
	c.Seconds += int(took.Seconds())
	if people < 2 {
		c.Alone++
	} else {
		c.TogetherSeconds += int(took.Seconds())
		c.TogetherTimed++
	}
}

// Card counts a card a player saw in a finished match.
func (s *Store) Card(gameID, name string, picked, won bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Cards == nil {
		s.d.Cards = map[string]map[string]*Card{}
	}
	if s.d.Cards[gameID] == nil {
		s.d.Cards[gameID] = map[string]*Card{}
	}
	c := s.d.Cards[gameID][name]
	if c == nil {
		c = &Card{}
		s.d.Cards[gameID][name] = c
	}
	c.Seen++
	if picked {
		c.Picked++
		if won {
			c.Won++
		}
	}
	s.dirty = true
}

// Request counts a message of a player and how long the server was busy with it.
func (s *Store) Request(took time.Duration) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.today().Requests.add(took)
}

// BotMove counts a move of a bot, how long it thought and whether the game
// took the move.
func (s *Store) BotMove(took time.Duration, ok bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.today()
	d.Bots.add(took)
	if !ok {
		d.Errors++
	}
}

// Report is everything there is to show.
type Report struct {
	Since    int64    `json:"since"`
	Visitors int      `json:"visitors"`
	Players  int      `json:"players"`
	Peak     int      `json:"peak"`
	PeakAt   int64    `json:"peakAt"`
	Online   int      `json:"online"`
	Days     []Day    `json:"days"`
	Hours    [24]int  `json:"hours"`
	Samples  []Sample `json:"samples"`
	Server   Server   `json:"server"`

	Cards map[string]map[string]Card `json:"cards"`
}

// Report copies the counts.
func (s *Store) Report() Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.today() // a quiet day is a day too
	r := Report{
		Since: s.d.Since, Visitors: len(s.d.Browsers), Players: s.d.Players,
		Peak: s.d.Peak, PeakAt: s.d.PeakAt, Online: s.online, Hours: s.d.Hours,
		Samples: append([]Sample{}, s.d.Samples...),
		Server:  serverNow(),
	}
	r.Server.Starts = s.d.Starts
	r.Server.UpSeconds = int(s.now().Sub(s.booted).Seconds())
	for _, d := range s.d.Days {
		cp := *d
		cp.Games = map[string]*Count{}
		for id, c := range d.Games {
			n := *c
			cp.Games[id] = &n
		}
		r.Days = append(r.Days, cp)
	}
	r.Cards = map[string]map[string]Card{}
	for id, cards := range s.d.Cards {
		r.Cards[id] = map[string]Card{}
		for name, c := range cards {
			r.Cards[id][name] = *c
		}
	}
	return r
}
