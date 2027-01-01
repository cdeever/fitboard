// Package tiles says what the larger display shows, and works it out
// (ADR-0008). To change the tiles, change Pages.
package tiles

import (
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
)

// Unit is what a tile counts in.
type Unit string

const (
	Miles   Unit = "mi"
	Yards   Unit = "yd"
	Minutes Unit = "min"
	Visits  Unit = "visits" // days with any of a tile's sports
	Races   Unit = "races"  // triathlons
)

// Tile is one tile: what it is called, and what it counts.
type Tile struct {
	ID, Name string
	Unit     Unit
	Color    string // RRGGBB
	Sports   []garmin.Sport
}

const (
	green  = "50c8a0"
	blue   = "64aaff"
	violet = "be96ff"
	pink   = "ff8caf"
	orange = "ffaf5a"
	teal   = "5acdd7"
)

// PerPage is how many tiles the display has room for.
const PerPage = 4

// Pages are the tiles in the order the display shows them.
var Pages = [][]Tile{
	{
		{"run", "RUN", Miles, green, of(garmin.Run)},
		{"gym", "GYM", Visits, orange, of(garmin.Strength, garmin.Treadmill, garmin.Stairs, garmin.RowIndoor, garmin.BikeIndoor)},
		{"row-indoor", "ROW INDOOR", Minutes, blue, of(garmin.RowIndoor)},
		{"jump-rope", "JUMPROPE", Minutes, pink, of(garmin.JumpRope)},
	},
	{
		{"strength", "STRENGTH", Minutes, orange, of(garmin.Strength)},
		{"treadmill", "TREADMILL", Miles, green, of(garmin.Treadmill)},
		{"stairs", "STAIR STEPPER", Minutes, teal, of(garmin.Stairs)},
		{"bike-indoor", "BIKE INDOOR", Minutes, violet, of(garmin.BikeIndoor)},
	},
	{
		{"bike", "BIKE", Miles, violet, of(garmin.Bike)},
		{"mtb", "MTB", Miles, orange, of(garmin.MTB)},
		{"trail-run", "TRAIL RUN", Miles, green, of(garmin.TrailRun)},
		{"skating", "INLINE SKATING", Miles, pink, of(garmin.Skating)},
	},
	{
		{"pool-swim", "POOL SWIM", Yards, blue, of(garmin.PoolSwim)},
		{"open-water", "OPEN WATER", Miles, teal, of(garmin.OpenWater)},
		{"triathlon", "TRIATHLON", Races, orange, of(garmin.Multisport)},
	},
}

func of(s ...garmin.Sport) []garmin.Sport { return s }

// At works out a tile's numbers as they stand at now, in now's time zone.
func (t Tile) At(activities []garmin.Activity, now time.Time) numbers.Sums {
	var entries []numbers.Entry
	visited := map[time.Time]bool{}
	for _, a := range activities {
		day, ok := numbers.DayOf(a, now)
		if !ok || !t.has(a.Sport()) {
			continue
		}
		amount := 1.0
		switch t.Unit {
		case Miles:
			amount = a.Metres / 1609.344
		case Yards:
			amount = a.Metres / 0.9144
		case Minutes:
			amount = a.Seconds / 60
		case Visits:
			if visited[day] {
				continue
			}
			visited[day] = true
		case Races:
			if !isTriathlon(a, activities) {
				continue
			}
		}
		entries = append(entries, numbers.Entry{Day: day, Amount: amount})
	}
	return numbers.Sum(entries, now)
}

// LastRace is the name of the race on the last day of a tile's sports, and ""
// when there was none that day.
func (t Tile) LastRace(activities []garmin.Activity, now time.Time) string {
	return numbers.LastRace(activities, now, func(a garmin.Activity) bool {
		return t.has(a.Sport()) && (t.Unit != Races || isTriathlon(a, activities))
	})
}

func (t Tile) has(s garmin.Sport) bool {
	for _, have := range t.Sports {
		if s == have {
			return true
		}
	}
	return false
}

// isTriathlon says whether a multisport activity has a swim, a ride and a run.
// What is kept does not say whose legs are whose, but a leg is listed under
// its activity's date, and starts no earlier.
func isTriathlon(whole garmin.Activity, activities []garmin.Activity) bool {
	var swam, rode, ran bool
	for _, a := range activities {
		if a.Listed != whole.Listed || a.Start.Before(whole.Start) {
			continue
		}
		swam = swam || a.Sport() == garmin.OpenWater || a.Sport() == garmin.PoolSwim
		rode = rode || a.IsRide()
		ran = ran || a.IsRun()
	}
	return swam && rode && ran
}
