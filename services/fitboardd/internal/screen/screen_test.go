package screen

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	_ "time/tzdata"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
)

func eastern(t *testing.T) *time.Location {
	t.Helper()
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestTheMessage(t *testing.T) {
	now := time.Date(2027, 1, 9, 9, 0, 0, 0, eastern(t))
	read := time.Date(2027, 1, 9, 13, 45, 12, 0, time.UTC)
	for _, c := range []struct {
		n    numbers.Sport
		want string
	}{
		{numbers.Sport{Sums: numbers.Sums{Day: 3.1149, Week: 12.4, Month: 21.746, Year: 21.746, Ever: true}, Streak: 5},
			`{"date":"2027-01-09","miles":{"day":3.11,"week":12.4,"month":21.75,"year":21.75},"days_since":0,"streak":5,"read":"2027-01-09T08:45:12-05:00"}`},
		{numbers.Sport{Sums: numbers.Sums{Ever: true}, Race: "Harvest Moon 5K"},
			`{"date":"2027-01-09","miles":{"day":0,"week":0,"month":0,"year":0},"days_since":0,"race":"Harvest Moon 5K","streak":0,"read":"2027-01-09T08:45:12-05:00"}`},
		{numbers.Sport{},
			`{"date":"2027-01-09","miles":{"day":0,"week":0,"month":0,"year":0},"days_since":null,"streak":0,"read":"2027-01-09T08:45:12-05:00"}`},
	} {
		got, err := Now(c.n, now, read)
		if err != nil || string(got) != c.want {
			t.Errorf("got  %s (%v)\nwant %s", got, err, c.want)
		}
	}
}

func TestTheMonthsMessage(t *testing.T) {
	got, err := Months([]numbers.Month{
		{First: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Miles: 42.704, Count: 9, Longest: 8.1, Active: 17, Year: 296.306},
	}, false)
	want := `{"months":[{"month":"2026-12","miles":42.7,"runs":9,"longest":8.1,"active":17,"year":296.31}]}`
	if err != nil || string(got) != want {
		t.Errorf("got  %s (%v)\nwant %s", got, err, want)
	}

	// The display takes 4 KB: as many as are sent, at their longest, fit.
	full := make([]numbers.Month, monthsBack)
	for i := range full {
		full[i] = numbers.Month{First: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Miles: 9999.99, Count: 999, Longest: 999.99, Active: 31, Year: 99999.99}
	}
	if got, _ := Months(full, true); len(got) > 4096 {
		t.Errorf("%d bytes", len(got))
	}
}

func TestEachSportHasItsOwnMessages(t *testing.T) {
	now := time.Date(2027, 1, 9, 9, 0, 0, 0, eastern(t))
	at := func(kind, local string, metres float64) garmin.Activity {
		return garmin.Activity{Type: kind, Local: local, Start: now.AddDate(0, -2, 0), Metres: metres}
	}
	got, err := Messages([]garmin.Activity{
		at("running", "2027-01-09T07:00:00", 1609.344), at("cycling", "2027-01-08T07:00:00", 16093.44),
		at("cycling", "2026-12-08T07:00:00", 32186.88),
	}, now, now)
	if err != nil || len(got) != 5 {
		t.Fatalf("%d messages, %v", len(got), err)
	}
	for i, want := range []struct{ name, has string }{
		{"running", `"miles":{"day":1,"week":1,"month":1,"year":1},"days_since":0,"streak":2`},
		{"running-months", `{"month":"2026-12","miles":0,"runs":0,"longest":0,"active":1,"year":0}`},
		{"biking", `"miles":{"day":0,"week":10,"month":10,"year":10},"days_since":1,"streak":2`},
		{"biking-months", `{"month":"2026-12","miles":20,"rides":1,"longest":20,"active":1,"year":20}`},
		{"tiles", `{"date":"2027-01-09","streak":2,"read":"2027-01-09T09:00:00-05:00","pages":[[{"id":"run","name":"RUN","unit":"mi","color":"50c8a0","days_since":0,"day":1,"week":1,"month":1,"year":1},{"id":"gym","name":"GYM","unit":"visits","color":"ffaf5a","days_since":null,`},
	} {
		if got[i].Name != want.name || !strings.Contains(string(got[i].Payload), want.has) {
			t.Errorf("%s: %s\nwant %s: … %s", got[i].Name, got[i].Payload, want.name, want.has)
		}
	}
}

func TestTheTilesFitTheDisplay(t *testing.T) {
	now := time.Date(2027, 1, 9, 9, 0, 0, 0, eastern(t))
	// A race with a long name in every tile, and far more miles than anyone.
	var all []garmin.Activity
	for _, kind := range []string{"running", "trail_running", "treadmill_running", "cycling", "mountain_biking",
		"indoor_cycling", "indoor_rowing", "stair_climbing", "strength_training", "jump_rope", "inline_skating",
		"lap_swimming", "multi_sport", "open_water_swimming"} {
		all = append(all, garmin.Activity{Type: kind, Local: "2027-01-09T07:00:00", Start: now.Add(-time.Hour),
			Metres: 1e8, Seconds: 1e7, Race: true, Name: strings.Repeat("é", 60)})
	}
	got, err := Tiles(all, now, now)
	if err != nil || strings.Count(string(got), `"race"`) != 15 || len(got) > 4096 {
		t.Errorf("%d bytes, %v", len(got), err)
	}
}

func TestTheDayIsNotAlways24Hours(t *testing.T) {
	l := eastern(t)
	for _, c := range []struct {
		now  time.Time
		want time.Duration
	}{
		{time.Date(2027, 1, 9, 23, 59, 0, 0, l), time.Minute},
		{time.Date(2027, 3, 14, 0, 0, 0, 0, l), 23 * time.Hour},
		{time.Date(2027, 11, 7, 0, 0, 0, 0, l), 25 * time.Hour},
	} {
		if got := untilMidnight(c.now); got != c.want {
			t.Errorf("%v: %v, want %v", c.now, got, c.want)
		}
	}
}

type fake struct {
	mu   sync.Mutex
	read time.Time
	down bool
	err  error
	sent []string
}

func (f *fake) Activities(context.Context) ([]garmin.Activity, error) { return nil, nil }
func (f *fake) LastRead(context.Context) (time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read, nil
}

func (f *fake) Send(m []Message) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down || f.err != nil {
		return false, f.err
	}
	f.sent = append(f.sent, string(m[0].Payload))
	return true, nil
}

func TestWhenItIsSent(t *testing.T) {
	l := eastern(t)
	synctest.Test(t, func(t *testing.T) {
		f := &fake{}
		p := New(f, func() time.Time { return time.Now().In(l) }, slog.New(slog.DiscardHandler))
		p.Sender = f
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() { p.Run(ctx); close(done) }()
		expect := func(what string, n int) {
			t.Helper()
			synctest.Wait()
			f.mu.Lock()
			defer f.mu.Unlock()
			if len(f.sent) != n {
				t.Fatalf("%s: %d sent, want %d", what, len(f.sent), n)
			}
		}

		p.Wake()
		expect("before Garmin is read", 0)
		set := func(read time.Time, err error, down bool) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.read, f.err, f.down = read, err, down
		}
		read := time.Now()
		set(read, nil, false)
		p.Wake()
		expect("after a read", 1)
		today := `"date":"` + time.Now().In(l).Format(time.DateOnly)
		time.Sleep(untilMidnight(time.Now().In(l)))
		expect("at midnight", 2)
		if !strings.Contains(f.sent[0], today) || strings.Contains(f.sent[1], today) {
			t.Errorf("midnight did not change the date: %q", f.sent)
		}
		set(read, errors.New("refused"), false)
		p.Wake()
		expect("refused", 2)
		set(read, nil, true)
		p.Wake()
		expect("not connected", 2)
		set(read, nil, false)
		p.Wake()
		expect("connected again", 3)

		cancel()
		<-done
	})
}
