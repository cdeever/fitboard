// Package screen makes the message each of the display's screens is drawn
// from, and says when to send it (ADR-0003, ADR-0006, ADR-0007, ADR-0008).
package screen

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
	"github.com/cdeever/fitboard/services/fitboardd/internal/tiles"
)

type miles struct {
	Day   float64 `json:"day"`
	Week  float64 `json:"week"`
	Month float64 `json:"month"`
	Year  float64 `json:"year"`
}

type sport struct {
	Date      string `json:"date"`
	Miles     miles  `json:"miles"`
	DaysSince *int   `json:"days_since"` // null when there was never one
	Race      string `json:"race,omitempty"`
	Streak    int    `json:"streak"`
	Read      string `json:"read"`
}

// Now is a sport's message at now, in now's time zone. read is when Garmin last
// answered.
func Now(n numbers.Sport, now, read time.Time) ([]byte, error) {
	m := sport{
		Date:   now.Format(time.DateOnly),
		Miles:  miles{hundredths(n.Day), hundredths(n.Week), hundredths(n.Month), hundredths(n.Year)},
		Race:   n.Race,
		Streak: n.Streak,
		Read:   read.In(now.Location()).Format(time.RFC3339),
	}
	if n.Ever {
		m.DaysSince = &n.DaysSince
	}
	return json.Marshal(m)
}

// monthsBack is how many months gone by the display can show.
const monthsBack = 24

type month struct {
	Month   string  `json:"month"`
	Miles   float64 `json:"miles"`
	Runs    *int    `json:"runs,omitempty"`  // running's
	Rides   *int    `json:"rides,omitempty"` // biking's
	Longest float64 `json:"longest"`
	Active  int     `json:"active"`
	Year    float64 `json:"year"`
}

// Months is a sport's message with the months gone by, newest first.
func Months(months []numbers.Month, rides bool) ([]byte, error) {
	out := make([]month, len(months))
	for i, m := range months {
		out[i] = month{Month: m.First.Format("2006-01"), Miles: hundredths(m.Miles),
			Longest: hundredths(m.Longest), Active: m.Active, Year: hundredths(m.Year)}
		if rides {
			out[i].Rides = &m.Count
		} else {
			out[i].Runs = &m.Count
		}
	}
	return json.Marshal(map[string]any{"months": out})
}

type tile struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	Color     string  `json:"color"`
	DaysSince *int    `json:"days_since"` // null when there was never one
	Race      string  `json:"race,omitempty"`
	Day       float64 `json:"day"`
	Week      float64 `json:"week"`
	Month     float64 `json:"month"`
	Year      float64 `json:"year"`
}

// Tiles is the larger display's message at now, in now's time zone.
func Tiles(activities []garmin.Activity, now, read time.Time) ([]byte, error) {
	pages := make([][]tile, len(tiles.Pages))
	for i, p := range tiles.Pages {
		for _, t := range p {
			n := t.At(activities, now)
			out := tile{ID: t.ID, Name: t.Name, Unit: string(t.Unit), Color: t.Color, Race: t.LastRace(activities, now),
				Day: hundredths(n.Day), Week: hundredths(n.Week), Month: hundredths(n.Month), Year: hundredths(n.Year)}
			if n.Ever {
				out.DaysSince = &n.DaysSince
			}
			pages[i] = append(pages[i], out)
		}
	}
	return json.Marshal(struct {
		Date   string   `json:"date"`
		Streak int      `json:"streak"`
		Read   string   `json:"read"`
		Pages  [][]tile `json:"pages"`
	}{now.Format(time.DateOnly), numbers.Streak(activities, now), read.In(now.Location()).Format(time.RFC3339), pages})
}

func hundredths(v float64) float64 { return math.Round(v*100) / 100 }

// Store is where the activities are.
type Store interface {
	Activities(ctx context.Context) ([]garmin.Activity, error)
	LastRead(ctx context.Context) (time.Time, error)
}

// Message is one retained message. Its name is the last part of its topic.
type Message struct {
	Name    string
	Payload []byte
}

// Messages are all that the displays are sent: for the smaller, each sport's
// numbers now and its months gone by, and for the larger, its tiles.
func Messages(activities []garmin.Activity, now, read time.Time) ([]Message, error) {
	var out []Message
	for _, s := range []struct {
		name  string
		is    func(garmin.Activity) bool
		rides bool
	}{{"running", garmin.Activity.IsRun, false}, {"biking", garmin.Activity.IsRide, true}} {
		current, err := Now(numbers.At(activities, now, s.is), now, read)
		if err != nil {
			return nil, err
		}
		months, err := Months(numbers.Months(activities, now, monthsBack, s.is), s.rides)
		if err != nil {
			return nil, err
		}
		out = append(out, Message{s.name, current}, Message{s.name + "-months", months})
	}
	tiles, err := Tiles(activities, now, read)
	if err != nil {
		return nil, err
	}
	return append(out, Message{"tiles", tiles}), nil
}

// Sender sends the messages to the display. It returns false when there is no
// connection; a new connection asks for them again.
type Sender interface {
	Send(messages []Message) (sent bool, err error)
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
	messages, err := Messages(activities, now, read)
	if err != nil {
		return err
	}
	sent, err := p.Sender.Send(messages)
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
