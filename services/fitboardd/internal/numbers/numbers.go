// Package numbers does the sums for the display. It is given activities and
// a moment, and touches neither the network nor the clock (ADR-0001).
package numbers

import (
	"strings"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
)

const metresPerMile = 1609.344

// Sums are amounts added up over the calendar's periods so far.
type Sums struct {
	// Since the start of the day, the week (Sunday), the month and the year.
	Day, Week, Month, Year float64
	// Ever is false when there has been none at all, and DaysSince then says
	// nothing.
	Ever bool
	// DaysSince is the days since the last one: 0 on the day of one.
	DaysSince int
}

// Entry is an amount on a day.
type Entry struct {
	Day    time.Time // as DayOf gives it
	Amount float64
}

// Sum adds entries up as they stand at now, in now's time zone.
func Sum(entries []Entry, now time.Time) Sums {
	today := date(now)
	week := today.AddDate(0, 0, -int(today.Weekday()))
	month := today.AddDate(0, 0, 1-today.Day())
	year := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC)

	var s Sums
	var last time.Time
	for _, e := range entries {
		if !s.Ever || e.Day.After(last) {
			s.Ever, last = true, e.Day
		}
		if !e.Day.Before(year) {
			s.Year += e.Amount
		}
		if !e.Day.Before(month) {
			s.Month += e.Amount
		}
		if !e.Day.Before(week) {
			s.Week += e.Amount
		}
		if e.Day.Equal(today) {
			s.Day += e.Amount
		}
	}
	if s.Ever {
		s.DaysSince = int(today.Sub(last).Hours() / 24)
	}
	return s
}

// Sport is what the screen of one sport shows, in miles.
type Sport struct {
	Sums
	// Streak is the days in a row with an activity of any sport. A day not
	// yet over does not break it.
	Streak int
	// Race is the last one's name, if it was a race: see LastRace.
	Race string
}

// At works out a sport's numbers as they stand at now, in now's time zone. is
// says which activities are of the sport.
//
// An activity belongs to the date on the clock where it happened, as in
// Garmin Connect. One that has started counts today at the latest, though
// it was tomorrow already where it happened.
func At(activities []garmin.Activity, now time.Time, is func(garmin.Activity) bool) Sport {
	var entries []Entry
	for _, a := range activities {
		if day, ok := DayOf(a, now); ok && is(a) {
			entries = append(entries, Entry{day, a.Metres / metresPerMile})
		}
	}
	return Sport{Sum(entries, now), Streak(activities, now), LastRace(activities, now, is)}
}

// LastRace is the name of the race on the last day with an activity that is
// says yes to, and "" when there was none that day. A warm-up on the day does
// not hide it.
func LastRace(activities []garmin.Activity, now time.Time, is func(garmin.Activity) bool) string {
	var last time.Time
	name := ""
	for _, a := range activities {
		day, ok := DayOf(a, now)
		if !ok || day.Before(last) || !is(a) {
			continue
		}
		if day.After(last) {
			last, name = day, ""
		}
		if a.Race {
			if name = shorten(strings.TrimSpace(a.Name)); name == "" {
				name = "Race"
			}
		}
	}
	return name
}

// maxName is the most characters of a race's name that are shown.
const maxName = 40

func shorten(s string) string {
	if r := []rune(s); len(r) > maxName {
		return strings.TrimSpace(string(r[:maxName-1])) + "…"
	}
	return s
}

// Streak is described in Sport.
func Streak(activities []garmin.Activity, now time.Time) int {
	active := map[time.Time]bool{}
	for _, a := range activities {
		if day, ok := DayOf(a, now); ok {
			active[day] = true
		}
	}
	day := date(now)
	if !active[day] {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for ; active[day]; day = day.AddDate(0, 0, -1) {
		n++
	}
	return n
}

// Month is what the display shows of a month gone by.
type Month struct {
	First time.Time // its first day, in UTC
	Miles float64
	Count int // its runs, or rides
	// Longest is the miles of the longest of them.
	Longest float64
	// Active is its days with an activity of any sport.
	Active int
	// Year is the miles from the start of its year to its end.
	Year float64
}

// Months sums up the n months before now's, newest first. An activity belongs
// to a day, and to the sport, as in At.
func Months(activities []garmin.Activity, now time.Time, n int, is func(garmin.Activity) bool) []Month {
	today := date(now)
	months := make([]Month, n)
	active := make([]map[time.Time]bool, n)
	for i := range months {
		months[i].First = time.Date(today.Year(), today.Month()-time.Month(1+i), 1, 0, 0, 0, 0, time.UTC)
		active[i] = map[time.Time]bool{}
	}
	for _, a := range activities {
		day, ok := DayOf(a, now)
		if !ok {
			continue
		}
		miles := a.Metres / metresPerMile
		for i := range months {
			m := &months[i]
			if day.Year() != m.First.Year() || day.Month() > m.First.Month() {
				continue
			}
			if is(a) {
				m.Year += miles
			}
			if day.Month() != m.First.Month() {
				continue
			}
			active[i][day] = true
			if is(a) {
				m.Miles += miles
				m.Count++
				m.Longest = max(m.Longest, miles)
			}
		}
	}
	for i := range months {
		months[i].Active = len(active[i])
	}
	return months
}

// DayOf is the date an activity belongs to: see At. It is false for one that
// has not started, or has no date.
func DayOf(a garmin.Activity, now time.Time) (time.Time, bool) {
	if a.Start.After(now) || len(a.Local) < len(time.DateOnly) {
		return time.Time{}, false
	}
	day, err := time.Parse(time.DateOnly, a.Local[:len(time.DateOnly)])
	if err != nil {
		return time.Time{}, false
	}
	if today := date(now); day.After(today) {
		day = today
	}
	return day, true
}

// date is now's calendar date, held in UTC so that every day has 24 hours.
func date(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
