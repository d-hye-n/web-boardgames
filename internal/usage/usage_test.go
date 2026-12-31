package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	now := time.Date(2026, 12, 23, 14, 50, 0, 0, time.UTC) // 23:50 in Korea
	s := Open(path)
	s.now = func() time.Time { return now }
	s.Connect("browser-one")
	s.Connect("browser-one") // a second tab
	s.Connect("browser-two")
	s.Connect("") // an old page
	s.MatchStarted("yacht", []string{"browser-one", "browser-two"})
	s.MatchStarted("yacht", []string{"browser-one"})
	s.MatchFinished("yacht", 2, 90*time.Second)
	s.MatchFinished("yacht", 1, 30*time.Second)
	s.Card("yacht", "콤보", true, true)
	s.Card("yacht", "콤보", true, false)
	s.Card("yacht", "콤보", false, true)
	s.Disconnect()

	now = now.Add(20 * time.Minute) // the next day there
	s.Connect("browser-two")
	s.Connect("browser-three")
	s.BotMove(20*time.Millisecond, true)
	s.BotMove(40*time.Millisecond, false)
	s.Request(time.Millisecond)
	s.sample()

	check := func(r Report, online, starts int) {
		t.Helper()
		if r.Visitors != 3 || r.Players != 2 || r.Peak != 5 || r.Online != online || r.Server.Starts != starts {
			t.Errorf("visitors %d, players %d, peak %d, online %d, starts %d", r.Visitors, r.Players, r.Peak, r.Online, r.Server.Starts)
		}
		if len(r.Days) != 2 || r.Days[0].Date != "2026-12-23" || r.Days[1].Date != "2026-12-24" {
			t.Fatalf("days %+v", r.Days)
		}
		a, b := r.Days[0], r.Days[1]
		if a.Visitors != 2 || a.New != 2 || a.Players != 2 || a.Peak != 4 || *a.Games["yacht"] != (Count{Started: 2, Finished: 2, Alone: 1, Seconds: 120, TogetherSeconds: 90, TogetherTimed: 1}) {
			t.Errorf("first day %+v %+v", a, a.Games["yacht"])
		}
		if b.Visitors != 2 || b.New != 1 || b.Players != 0 || b.Peak != 5 || b.Bots != (Timing{2, 60, 40}) || b.Errors != 1 || b.Requests.N != 1 {
			t.Errorf("second day %+v", b)
		}
		if c := r.Cards["yacht"]["콤보"]; c != (Card{Seen: 3, Picked: 2, Won: 1}) {
			t.Errorf("card %+v", c)
		}
		if r.Hours[23] != 2 || len(r.Samples) != 1 || r.Samples[0].Online != 5 {
			t.Errorf("hours %v samples %v", r.Hours, r.Samples)
		}
	}
	check(s.Report(), 5, 1)
	s.Close()

	// A restart keeps the counts, without the connections.
	s = &Store{path: path, now: func() time.Time { return now }}
	s.load()
	s.d.Starts++
	check(s.Report(), 0, 2)
}

// A file from before matches of several people were timed on their own: a day
// tells their time only if nobody played alone.
func TestOldFileTogetherTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	old := `{"since":1,"starts":4,"days":[{"date":"2026-12-22","visitors":3,"games":{
		"yacht":{"started":3,"finished":2,"alone":0,"seconds":600},
		"seti":{"started":3,"finished":3,"alone":1,"seconds":900},
		"vegas":{"started":1,"finished":1,"alone":1,"seconds":50},
		"london":{"started":1,"finished":0,"alone":0,"seconds":0}}}]}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) // still that day
	check := func(when string, r Report, want map[string]Count) {
		t.Helper()
		if len(r.Days) != 1 || r.Days[0].Visitors != 3 {
			t.Fatalf("%s: days %+v", when, r.Days)
		}
		for id, c := range want {
			if got := *r.Days[0].Games[id]; got != c {
				t.Errorf("%s: %s is %+v, want %+v", when, id, got, c)
			}
		}
	}
	open := func() *Store {
		s := &Store{path: path, now: func() time.Time { return now }}
		s.load()
		return s
	}

	s := open()
	check("read", s.Report(), map[string]Count{
		"yacht":  {Started: 3, Finished: 2, Seconds: 600, TogetherSeconds: 600, TogetherTimed: 2},
		"seti":   {Started: 3, Finished: 3, Alone: 1, Seconds: 900},
		"vegas":  {Started: 1, Finished: 1, Alone: 1, Seconds: 50},
		"london": {Started: 1},
	})
	s.MatchFinished("yacht", 2, 100*time.Second)
	s.MatchFinished("yacht", 1, 10*time.Second)
	s.MatchFinished("seti", 3, 400*time.Second)
	s.save()

	// Reading it again adds nothing.
	check("read again", open().Report(), map[string]Count{
		"yacht": {Started: 3, Finished: 4, Alone: 1, Seconds: 710, TogetherSeconds: 700, TogetherTimed: 3},
		"seti":  {Started: 3, Finished: 4, Alone: 1, Seconds: 1300, TogetherSeconds: 400, TogetherTimed: 1},
	})
}

func TestBrokenFileIsPutAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "usage.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := Open(path)
	s.Connect("browser-one")
	s.Close()
	kept, _ := filepath.Glob(path + ".broken-*")
	raw, _ := os.ReadFile(path)
	if len(kept) != 1 || len(raw) < 20 {
		t.Errorf("kept %v, new file %q", kept, raw)
	}
}

func TestNilStore(t *testing.T) {
	var s *Store
	s.Connect("browser-one")
	s.MatchStarted("yacht", nil)
	s.MatchFinished("yacht", 1, 0)
	s.Request(0)
	s.BotMove(0, true)
	s.Disconnect()
	s.Close()
}
