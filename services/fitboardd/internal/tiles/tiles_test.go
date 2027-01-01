package tiles

import (
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
)

func did(kind, at string, metres, minutes float64) garmin.Activity {
	t, err := time.Parse("2006-01-02 15:04", at)
	if err != nil {
		panic(err)
	}
	return garmin.Activity{Type: kind, Listed: t.Format(time.DateOnly), Local: t.Format("2006-01-02T15:04:05"),
		Start: t, Metres: metres, Seconds: minutes * 60}
}

func find(t *testing.T, id string) Tile {
	t.Helper()
	for _, p := range Pages {
		for _, tile := range p {
			if tile.ID == id {
				return tile
			}
		}
	}
	t.Fatalf("there is no tile %s", id)
	return Tile{}
}

func check(t *testing.T, id string, activities []garmin.Activity, now time.Time, want numbers.Sums) {
	t.Helper()
	got := find(t, id).At(activities, now)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(got.Day, want.Day) || !near(got.Week, want.Week) || !near(got.Month, want.Month) ||
		!near(got.Year, want.Year) || got.Ever != want.Ever || got.DaysSince != want.DaysSince {
		t.Errorf("%s:\n got %+v\nwant %+v", id, got, want)
	}
}

// A Saturday.
var now = time.Date(2027, 2, 13, 20, 0, 0, 0, time.UTC)

const mile = 1609.344

func TestEachActivityHasItsOwnTile(t *testing.T) {
	a := []garmin.Activity{
		did("running", "2027-02-08 08:00", 3*mile, 30),
		did("trail_running", "2027-02-10 08:00", 5*mile, 60),
		did("treadmill_running", "2027-02-12 08:00", 2*mile, 20),
		did("lap_swimming", "2027-02-13 08:00", 914.4, 25),
		did("indoor_rowing", "2027-02-13 09:00", 0, 20),
	}
	check(t, "run", a, now, numbers.Sums{Week: 3, Month: 3, Year: 3, Ever: true, DaysSince: 5})
	check(t, "trail-run", a, now, numbers.Sums{Week: 5, Month: 5, Year: 5, Ever: true, DaysSince: 3})
	check(t, "treadmill", a, now, numbers.Sums{Week: 2, Month: 2, Year: 2, Ever: true, DaysSince: 1})
	check(t, "pool-swim", a, now, numbers.Sums{Day: 1000, Week: 1000, Month: 1000, Year: 1000, Ever: true})
	check(t, "row-indoor", a, now, numbers.Sums{Day: 20, Week: 20, Month: 20, Year: 20, Ever: true})
	check(t, "mtb", a, now, numbers.Sums{})
}

func TestAGymVisitIsADay(t *testing.T) {
	a := []garmin.Activity{
		did("strength_training", "2027-01-20 18:00", 0, 30),
		did("indoor_rowing", "2027-02-02 18:00", 0, 10), did("strength_training", "2027-02-02 18:15", 0, 30),
		did("stair_climbing", "2027-02-09 18:00", 0, 10), did("indoor_cycling", "2027-02-11 18:00", 0, 30),
		did("running", "2027-02-13 08:00", mile, 9), did("jump_rope", "2027-02-13 09:00", 0, 9), // not the gym
	}
	check(t, "gym", a, now, numbers.Sums{Week: 2, Month: 3, Year: 4, Ever: true, DaysSince: 2})
}

func TestOnlyATriathlonIsOne(t *testing.T) {
	race := []garmin.Activity{
		did("multi_sport", "2027-02-07 08:00", 30000, 150), did("open_water_swimming", "2027-02-07 08:00", 1500, 30),
		did("transition_v2", "2027-02-07 08:30", 100, 3), did("cycling", "2027-02-07 08:33", 20000, 50),
		did("running", "2027-02-07 09:30", 2*mile, 20),
	}
	check(t, "triathlon", race, now, numbers.Sums{Week: 1, Month: 1, Year: 1, Ever: true, DaysSince: 6})
	check(t, "run", race, now, numbers.Sums{Week: 2, Month: 2, Year: 2, Ever: true, DaysSince: 6})
	// A ride and then a run is not, though there was a swim before breakfast.
	brick := []garmin.Activity{
		did("lap_swimming", "2027-02-07 06:00", 1500, 30), did("multi_sport", "2027-02-07 08:00", 30000, 150),
		did("cycling", "2027-02-07 08:00", 20000, 50), did("running", "2027-02-07 09:30", 5000, 20),
	}
	check(t, "triathlon", brick, now, numbers.Sums{})
}

func TestThePages(t *testing.T) {
	seen := map[string]bool{}
	for i, p := range Pages {
		if len(p) == 0 || len(p) > PerPage {
			t.Errorf("page %d has %d tiles", i+1, len(p))
		}
		for _, tile := range p {
			if tile.ID == "" || tile.Name == "" || len(tile.Sports) == 0 || seen[tile.ID] {
				t.Errorf("a tile that is not whole, or is there twice: %+v", tile)
			}
			seen[tile.ID] = true
			if !regexp.MustCompile("^[0-9a-f]{6}$").MatchString(tile.Color) {
				t.Errorf("%s has the color %q", tile.ID, tile.Color)
			}
		}
	}
}

func TestTheLastRace(t *testing.T) {
	race := did("running", "2027-02-12 09:00", 5000, 25)
	race.Race, race.Name = true, " Harvest Moon 5K "
	warm, cool := did("running", "2027-02-12 08:30", 1000, 8), did("running", "2027-02-12 10:00", 1000, 8)
	before := did("running", "2027-02-10 08:00", 5000, 30)
	day := []garmin.Activity{before, warm, race, cool}
	expect := func(what, id string, a []garmin.Activity, want string) {
		t.Helper()
		if got := find(t, id).LastRace(a, now); got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	expect("between a warm-up and a cool-down", "run", day, "Harvest Moon 5K")
	expect("another tile", "trail-run", day, "")
	expect("a run since", "run", append(day, did("running", "2027-02-13 08:00", 5000, 30)), "")
	expect("none", "run", nil, "")
	race.Name = ""
	expect("with no name", "run", []garmin.Activity{race}, "Race")
	race.Name = strings.Repeat("é", 50)
	expect("a long name", "run", []garmin.Activity{race}, strings.Repeat("é", 39)+"…")
}
