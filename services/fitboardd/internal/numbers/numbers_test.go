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

var run = garmin.Activity.IsRun

func check(t *testing.T, got, want Sport) {
	t.Helper()
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(got.Day, want.Day) || !near(got.Week, want.Week) || !near(got.Month, want.Month) || !near(got.Year, want.Year) ||
		got.Ever != want.Ever || got.DaysSince != want.DaysSince || got.Streak != want.Streak {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestTheWeekStartsOnSunday(t *testing.T) {
	// 2027-01-10 is a Sunday.
	a := []garmin.Activity{ran("2027-01-09 08:00", 5), ran("2027-01-10 08:00", 3)}
	check(t, At(a, moment("2027-01-09 23:59", home), run), Sport{Sums: Sums{Day: 5, Week: 5, Month: 5, Year: 5, Ever: true}, Streak: 1})
	check(t, At(a, moment("2027-01-10 09:00", home), run), Sport{Sums: Sums{Day: 3, Week: 3, Month: 8, Year: 8, Ever: true}, Streak: 2})
	check(t, At(a, moment("2027-01-16 09:00", home), run), Sport{Sums: Sums{Week: 3, Month: 8, Year: 8, Ever: true, DaysSince: 6}})
	check(t, At(a, moment("2027-01-17 00:00", home), run), Sport{Sums: Sums{Month: 8, Year: 8, Ever: true, DaysSince: 7}})
}

func TestTheNewYearKeepsTheWeek(t *testing.T) {
	// 2027-01-01 is a Friday.
	a := []garmin.Activity{ran("2026-12-26 08:00", 9), ran("2026-12-28 08:00", 4), ran("2026-12-31 23:30", 2)}
	check(t, At(a, moment("2026-12-31 23:59", home), run), Sport{Sums: Sums{Day: 2, Week: 6, Month: 15, Year: 15, Ever: true}, Streak: 1})
	check(t, At(a, moment("2027-01-01 00:00", home), run), Sport{Sums: Sums{Week: 6, Ever: true, DaysSince: 1}, Streak: 1})
}

func TestTreadmillAndTrailCountAndRidesDoNot(t *testing.T) {
	a := []garmin.Activity{did("treadmill_running", "2027-01-05 08:00", 2, home), did("trail_running", "2027-01-05 18:00", 3, home),
		did("cycling", "2027-01-06 08:00", 20, home)}
	check(t, At(a, moment("2027-01-06 12:00", home), run), Sport{Sums: Sums{Week: 5, Month: 5, Year: 5, Ever: true, DaysSince: 1}, Streak: 2})
}

func TestTheStreak(t *testing.T) {
	a := []garmin.Activity{ran("2027-01-03 08:00", 1), did("cycling", "2027-01-05 08:00", 1, home),
		did("strength_training", "2027-01-06 08:00", 0, home), did("lap_swimming", "2027-01-07 08:00", 1, home)}
	for at, want := range map[string]int{
		"2027-01-07 12:00": 3, // the 4th was missed
		"2027-01-08 23:59": 3, // today is not over
		"2027-01-09 00:00": 0, // yesterday was missed
	} {
		if got := At(a, moment(at, home), run).Streak; got != want {
			t.Errorf("at %s: %d, want %d", at, got, want)
		}
	}
}

func TestDaysAreCountedAcrossAClockChange(t *testing.T) {
	// The clocks go forward on 2027-03-14.
	a := []garmin.Activity{ran("2027-03-13 23:00", 1)}
	if got := At(a, moment("2027-03-15 00:30", home), run).DaysSince; got != 2 {
		t.Errorf("%d days", got)
	}
}

func TestARunAheadOfHomeCountsToday(t *testing.T) {
	// Saturday morning in Tokyo is Friday evening at home.
	a := []garmin.Activity{did("running", "2027-01-09 07:00", 4, zone("Asia/Tokyo"))}
	check(t, At(a, moment("2027-01-08 18:00", home), run), Sport{Sums: Sums{Day: 4, Week: 4, Month: 4, Year: 4, Ever: true}, Streak: 1})
}

func TestWhatHasNotHappenedIsNotCounted(t *testing.T) {
	check(t, At([]garmin.Activity{ran("2027-01-09 08:00", 4)}, moment("2027-01-08 18:00", home), run), Sport{})
	check(t, At(nil, moment("2027-01-08 18:00", home), run), Sport{})
}

func TestMonthsGoneBy(t *testing.T) {
	a := []garmin.Activity{
		ran("2025-12-31 23:00", 7), // another year's miles
		ran("2026-01-05 08:00", 10),
		ran("2026-11-01 08:00", 3), ran("2026-11-30 08:00", 5), ran("2026-11-30 18:00", 2),
		did("cycling", "2026-11-12 08:00", 20, home), did("strength_training", "2026-11-30 12:00", 0, home),
		ran("2026-12-31 08:00", 4),
		ran("2027-01-31 08:00", 6), // this month, which is not one of them
	}
	// From a 31st: the month before has no such day.
	got := Months(a, moment("2027-01-31 12:00", home), 13, run)
	want := map[int]Month{
		0:  {Miles: 4, Count: 1, Longest: 4, Active: 1, Year: 24},
		1:  {Miles: 10, Count: 3, Longest: 5, Active: 3, Year: 20},
		2:  {Year: 10},
		11: {Miles: 10, Count: 1, Longest: 10, Active: 1, Year: 10},
		12: {Miles: 7, Count: 1, Longest: 7, Active: 1, Year: 7},
	}
	for i, name := range []string{"2026-12", "2026-11", "2026-10", "2026-09", "2026-08", "2026-07", "2026-06",
		"2026-05", "2026-04", "2026-03", "2026-02", "2026-01", "2025-12"} {
		if g := got[i].First.Format("2006-01"); g != name {
			t.Errorf("month %d is %s, want %s", i, g, name)
		}
		w, ok := want[i]
		if !ok {
			continue
		}
		g := got[i]
		near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
		if !near(g.Miles, w.Miles) || g.Count != w.Count || !near(g.Longest, w.Longest) || g.Active != w.Active || !near(g.Year, w.Year) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, g, w)
		}
		// It agrees with the running screen's, at its last minute.
		at := At(a, time.Date(g.First.Year(), g.First.Month()+1, 1, 0, 0, 0, 0, home).Add(-time.Minute), run)
		if !near(at.Month, g.Miles) || !near(at.Year, g.Year) {
			t.Errorf("%s: the running screen said %v and %v", name, at.Month, at.Year)
		}
	}
}

func TestRidesAreCountedApart(t *testing.T) {
	a := []garmin.Activity{
		ran("2027-01-09 08:00", 5),
		did("cycling", "2026-12-30 08:00", 30, home), did("road_biking", "2027-01-05 08:00", 20, home),
		did("indoor_cycling", "2027-01-08 18:00", 0, home), // no distance, and still a ride
	}
	now, ride := moment("2027-01-09 12:00", home), garmin.Activity.IsRide
	check(t, At(a, now, ride), Sport{Sums: Sums{Week: 20, Month: 20, Year: 20, Ever: true, DaysSince: 1}, Streak: 2})
	check(t, At(a, now, run), Sport{Sums: Sums{Day: 5, Week: 5, Month: 5, Year: 5, Ever: true}, Streak: 2})
	check(t, At(a[:1], now, ride), Sport{Streak: 1})
	if m := Months(a, now, 1, ride)[0]; m.Miles != 30 || m.Count != 1 || m.Longest != 30 || m.Active != 1 {
		t.Errorf("%+v", m)
	}
}
