// Package numbers does the sums for the display. It is given activities and
// a moment, and touches neither the network nor the clock (ADR-0001).
package numbers

import (
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
)

const metresPerMile = 1609.344

// Running is what the running screen shows.
type Running struct {
	// Miles since the start of the day, the week (Sunday), the month and
	// the year.
	Day, Week, Month, Year float64
	// EverRan is false when there is no run at all, and DaysSince then says
	// nothing.
	EverRan bool
	// DaysSince is the days since the last run: 0 on the day of one.
	DaysSince int
	// Streak is the days in a row with an activity of any sport. A day not
	// yet over does not break it.
	Streak int
}

// At works out the numbers as they stand at now, in now's time zone.
//
// An activity belongs to the date on the clock where it happened, as in
// Garmin Connect. One that has started counts today at the latest, though
// it was tomorrow already where it happened.
func At(activities []garmin.Activity, now time.Time) Running {
	today := date(now)
	week := today.AddDate(0, 0, -int(today.Weekday()))
	month := today.AddDate(0, 0, 1-today.Day())
	year := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC)

	var r Running
	var last time.Time
	active := map[time.Time]bool{}
	for _, a := range activities {
		if a.Start.After(now) || len(a.Local) < len(time.DateOnly) {
			continue
		}
		day, err := time.Parse(time.DateOnly, a.Local[:len(time.DateOnly)])
		if err != nil {
			continue
		}
		if day.After(today) {
			day = today
		}
		active[day] = true
		if !a.IsRun() {
			continue
		}
		if !r.EverRan || day.After(last) {
			r.EverRan, last = true, day
		}
		miles := a.Metres / metresPerMile
		if !day.Before(year) {
			r.Year += miles
		}
		if !day.Before(month) {
			r.Month += miles
		}
		if !day.Before(week) {
			r.Week += miles
		}
		if day.Equal(today) {
			r.Day += miles
		}
	}
	if r.EverRan {
		r.DaysSince = int(today.Sub(last).Hours() / 24)
	}
	day := today
	if !active[day] {
		day = day.AddDate(0, 0, -1)
	}
	for ; active[day]; day = day.AddDate(0, 0, -1) {
		r.Streak++
	}
	return r
}

// date is now's calendar date, held in UTC so that every day has 24 hours.
func date(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
