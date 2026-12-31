// Package screen makes the message each of the display's screens is drawn
// from, and says when to send it (ADR-0003, ADR-0006).
package screen

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
)

type miles struct {
	Day   float64 `json:"day"`
	Week  float64 `json:"week"`
	Month float64 `json:"month"`
	Year  float64 `json:"year"`
}

type running struct {
	Date      string `json:"date"`
	Miles     miles  `json:"miles"`
	DaysSince *int   `json:"days_since"` // null when there was never a run
	Streak    int    `json:"streak"`
	Read      string `json:"read"`
}

// Running is the running screen's message at now, in now's time zone. read is
// when Garmin last answered.
func Running(n numbers.Running, now, read time.Time) ([]byte, error) {
	m := running{
		Date:   now.Format(time.DateOnly),
		Miles:  miles{hundredths(n.Day), hundredths(n.Week), hundredths(n.Month), hundredths(n.Year)},
		Streak: n.Streak,
		Read:   read.In(now.Location()).Format(time.RFC3339),
	}
	if n.EverRan {
		m.DaysSince = &n.DaysSince
	}
	return json.Marshal(m)
}

// monthsBack is how many months gone by the display can show.
const monthsBack = 24

type month struct {
	Month   string  `json:"month"`
	Miles   float64 `json:"miles"`
	Runs    int     `json:"runs"`
	Longest float64 `json:"longest"`
	Active  int     `json:"active"`
	Year    float64 `json:"year"`
}

// Months is the message with the months gone by, newest first.
func Months(months []numbers.Month) ([]byte, error) {
	out := make([]month, len(months))
	for i, m := range months {
		out[i] = month{m.First.Format("2006-01"), hundredths(m.Miles), m.Runs, hundredths(m.Longest), m.Active, hundredths(m.Year)}
	}
	return json.Marshal(map[string]any{"months": out})
}

func hundredths(v float64) float64 { return math.Round(v*100) / 100 }

// Store is where the activities are.
type Store interface {
	Activities(ctx context.Context) ([]garmin.Activity, error)
	LastRead(ctx context.Context) (time.Time, error)
}

// Sender sends the messages to the display. It returns false when there is no
// connection; a new connection asks for them again.
type Sender interface {
	Send(running, months []byte) (sent bool, err error)
}

// Publisher keeps the display's messages true to the store and the date.
type Publisher struct {
	Store  Store
	Sender Sender
	Now    func() time.Time // in the owner's time zone
	Log    *slog.Logger

	wake chan struct{}
}

// New returns a Publisher; Sender may be set after it, before Run.
func New(store Store, now func() time.Time, log *slog.Logger) *Publisher {
	return &Publisher{Store: store, Now: now, Log: log, wake: make(chan struct{}, 1)}
}

// Wake asks for the message to be sent again. It never waits.
func (p *Publisher) Wake() {
	select {
	case p.wake <- struct{}{}:
	default: // one is already due
	}
}

// Run sends the message whenever it is woken, and at each midnight, until ctx
// ends.
func (p *Publisher) Run(ctx context.Context) {
	for {
		midnight := time.NewTimer(untilMidnight(p.Now()))
		select {
		case <-ctx.Done():
			midnight.Stop()
			return
		case <-p.wake:
		case <-midnight.C:
		}
		midnight.Stop()
		if err := p.send(ctx); err != nil && ctx.Err() == nil {
			p.Log.Error("sending the numbers failed", "err", err)
		}
	}
}

func (p *Publisher) send(ctx context.Context) error {
	read, err := p.Store.LastRead(ctx)
	if err != nil || read.IsZero() {
		return err // nothing is sent until Garmin has been read
	}
	activities, err := p.Store.Activities(ctx)
	if err != nil {
		return err
	}
	now := p.Now()
	payload, err := Running(numbers.At(activities, now), now, read)
	if err != nil {
		return err
	}
	months, err := Months(numbers.Months(activities, now, monthsBack))
	if err != nil {
		return err
	}
	sent, err := p.Sender.Send(payload, months)
	if err != nil {
		return err
	}
	if sent {
		p.Log.Info("sent the numbers", "date", now.Format(time.DateOnly))
	}
	return nil
}

// untilMidnight is how long the owner's day still lasts, which is not always
// what is left of 24 hours.
func untilMidnight(now time.Time) time.Duration {
	y, m, d := now.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, now.Location()).Sub(now)
}
