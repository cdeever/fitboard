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
		{numbers.Sport{Day: 3.1149, Week: 12.4, Month: 21.746, Year: 21.746, Ever: true, Streak: 5},
			`{"date":"2027-01-09","miles":{"day":3.11,"week":12.4,"month":21.75,"year":21.75},"days_since":0,"streak":5,"read":"2027-01-09T08:45:12-05:00"}`},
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
	if err != nil || len(got) != 4 {
		t.Fatalf("%d messages, %v", len(got), err)
	}
	for i, want := range []struct{ name, has string }{
		{"running", `"miles":{"day":1,"week":1,"month":1,"year":1},"days_since":0,"streak":2`},
		{"running-months", `{"month":"2026-12","miles":0,"runs":0,"longest":0,"active":1,"year":0}`},
		{"biking", `"miles":{"day":0,"week":10,"month":10,"year":10},"days_since":1,"streak":2`},
		{"biking-months", `{"month":"2026-12","miles":20,"rides":1,"longest":20,"active":1,"year":20}`},
	} {
		if got[i].Name != want.name || !strings.Contains(string(got[i].Payload), want.has) {
			t.Errorf("%s: %s\nwant %s: … %s", got[i].Name, got[i].Payload, want.name, want.has)
		}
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
