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
		n    numbers.Running
		want string
	}{
		{numbers.Running{Day: 3.1149, Week: 12.4, Month: 21.746, Year: 21.746, EverRan: true, Streak: 5},
			`{"date":"2027-01-09","miles":{"day":3.11,"week":12.4,"month":21.75,"year":21.75},"days_since":0,"streak":5,"read":"2027-01-09T08:45:12-05:00"}`},
		{numbers.Running{},
			`{"date":"2027-01-09","miles":{"day":0,"week":0,"month":0,"year":0},"days_since":null,"streak":0,"read":"2027-01-09T08:45:12-05:00"}`},
	} {
		got, err := Running(c.n, now, read)
		if err != nil || string(got) != c.want {
			t.Errorf("got  %s (%v)\nwant %s", got, err, c.want)
		}
	}
}

func TestTheMonthsMessage(t *testing.T) {
	got, err := Months([]numbers.Month{
		{First: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Miles: 42.704, Runs: 9, Longest: 8.1, Active: 17, Year: 296.306},
	})
	want := `{"months":[{"month":"2026-12","miles":42.7,"runs":9,"longest":8.1,"active":17,"year":296.31}]}`
	if err != nil || string(got) != want {
		t.Errorf("got  %s (%v)\nwant %s", got, err, want)
	}

	// The display takes 4 KB: as many as are sent, at their longest, fit.
	full := make([]numbers.Month, monthsBack)
	for i := range full {
		full[i] = numbers.Month{First: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Miles: 9999.99, Runs: 999, Longest: 999.99, Active: 31, Year: 99999.99}
	}
	if got, _ := Months(full); len(got) > 4096 {
		t.Errorf("%d bytes", len(got))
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

func (f *fake) Send(p, _ []byte) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down || f.err != nil {
		return false, f.err
	}
	f.sent = append(f.sent, string(p))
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
