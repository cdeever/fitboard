package numbers

import (
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
)

var home = zone("America/New_York")

func zone(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

func moment(s string, in *time.Location) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, in)
	if err != nil {
		panic(err)
	}
	return t
}

func did(kind, at string, miles float64, in *time.Location) garmin.Activity {
	t := moment(at, in)
	return garmin.Activity{Type: kind, Local: t.Format("2006-01-02T15:04:05"), Start: t.UTC(), Metres: miles * metresPerMile}
}

func ran(at string, miles float64) garmin.Activity { return did("running", at, miles, home) }

func check(t *testing.T, got, want Running) {
	t.Helper()
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(got.Day, want.Day) || !near(got.Week, want.Week) || !near(got.Month, want.Month) || !near(got.Year, want.Year) ||
		got.EverRan != want.EverRan || got.DaysSince != want.DaysSince || got.Streak != want.Streak {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestTheWeekStartsOnSunday(t *testing.T) {
	// 2027-01-10 is a Sunday.
	a := []garmin.Activity{ran("2027-01-09 08:00", 5), ran("2027-01-10 08:00", 3)}
	check(t, At(a, moment("2027-01-09 23:59", home)), Running{Day: 5, Week: 5, Month: 5, Year: 5, EverRan: true, Streak: 1})
	check(t, At(a, moment("2027-01-10 09:00", home)), Running{Day: 3, Week: 3, Month: 8, Year: 8, EverRan: true, Streak: 2})
	check(t, At(a, moment("2027-01-16 09:00", home)), Running{Week: 3, Month: 8, Year: 8, EverRan: true, DaysSince: 6})
	check(t, At(a, moment("2027-01-17 00:00", home)), Running{Month: 8, Year: 8, EverRan: true, DaysSince: 7})
}

func TestTheNewYearKeepsTheWeek(t *testing.T) {
	// 2027-01-01 is a Friday.
	a := []garmin.Activity{ran("2026-12-26 08:00", 9), ran("2026-12-28 08:00", 4), ran("2026-12-31 23:30", 2)}
	check(t, At(a, moment("2026-12-31 23:59", home)), Running{Day: 2, Week: 6, Month: 15, Year: 15, EverRan: true, Streak: 1})
	check(t, At(a, moment("2027-01-01 00:00", home)), Running{Week: 6, EverRan: true, DaysSince: 1, Streak: 1})
}

func TestTreadmillAndTrailCountAndRidesDoNot(t *testing.T) {
	a := []garmin.Activity{did("treadmill_running", "2027-01-05 08:00", 2, home), did("trail_running", "2027-01-05 18:00", 3, home),
		did("cycling", "2027-01-06 08:00", 20, home)}
	check(t, At(a, moment("2027-01-06 12:00", home)), Running{Week: 5, Month: 5, Year: 5, EverRan: true, DaysSince: 1, Streak: 2})
}

func TestTheStreak(t *testing.T) {
	a := []garmin.Activity{ran("2027-01-03 08:00", 1), did("cycling", "2027-01-05 08:00", 1, home),
		did("strength_training", "2027-01-06 08:00", 0, home), did("lap_swimming", "2027-01-07 08:00", 1, home)}
	for at, want := range map[string]int{
		"2027-01-07 12:00": 3, // the 4th was missed
		"2027-01-08 23:59": 3, // today is not over
		"2027-01-09 00:00": 0, // yesterday was missed
	} {
		if got := At(a, moment(at, home)).Streak; got != want {
			t.Errorf("at %s: %d, want %d", at, got, want)
		}
	}
}

func TestDaysAreCountedAcrossAClockChange(t *testing.T) {
	// The clocks go forward on 2027-03-14.
	a := []garmin.Activity{ran("2027-03-13 23:00", 1)}
	if got := At(a, moment("2027-03-15 00:30", home)).DaysSince; got != 2 {
		t.Errorf("%d days", got)
	}
}

func TestARunAheadOfHomeCountsToday(t *testing.T) {
	// Saturday morning in Tokyo is Friday evening at home.
	a := []garmin.Activity{did("running", "2027-01-09 07:00", 4, zone("Asia/Tokyo"))}
	check(t, At(a, moment("2027-01-08 18:00", home)), Running{Day: 4, Week: 4, Month: 4, Year: 4, EverRan: true, Streak: 1})
}

func TestWhatHasNotHappenedIsNotCounted(t *testing.T) {
	check(t, At([]garmin.Activity{ran("2027-01-09 08:00", 4)}, moment("2027-01-08 18:00", home)), Running{})
	check(t, At(nil, moment("2027-01-08 18:00", home)), Running{})
}
