package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
)

var (
	ctx = context.Background()
	at  = time.Unix(1_800_000_000, 0)
)

func act(id int64, day string) garmin.Activity {
	start, _ := time.Parse("2006-01-02", day)
	return garmin.Activity{ID: id, Type: "running", Listed: day, Local: day + "T00:00:00", Start: start, Metres: 1609.344, Seconds: 600}
}

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func ids(t *testing.T, s *Store) []int64 {
	t.Helper()
	all, err := s.Activities(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out := []int64{}
	for _, a := range all {
		out = append(out, a.ID)
	}
	return out
}

func same(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func replace(t *testing.T, s *Store, from string, a ...garmin.Activity) {
	t.Helper()
	if err := s.Replace(ctx, from, a, at); err != nil {
		t.Fatal(err)
	}
}

func TestActivitiesSurviveAReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "with space?.db")
	s := open(t, path)
	want := act(1, "2027-01-01")
	replace(t, s, "", want)
	s.Close()
	s = open(t, path)
	got, err := s.Activities(ctx)
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", info.Mode(), err)
	}
}

func TestARecentReadReplacesOnlyItsDays(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	replace(t, s, "", act(1, "2026-12-01"), act(2, "2027-01-02"), act(3, "2027-01-03"))
	replace(t, s, "2027-01-02", act(3, "2027-01-03"), act(4, "2027-01-04")) // 2 was deleted in Garmin
	if got := ids(t, s); !same(got, []int64{1, 3, 4}) {
		t.Fatalf("got %v", got)
	}
}

func TestAMovedActivityIsKeptOnce(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	replace(t, s, "", act(1, "2026-12-01"))
	replace(t, s, "2027-01-01", act(1, "2027-01-02"))
	if got := ids(t, s); !same(got, []int64{1}) {
		t.Fatalf("got %v", got)
	}
}

func TestAnEmptyHistoryDoesNotWipeTheStore(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	replace(t, s, "") // a new account: empty before and after
	replace(t, s, "", act(1, "2026-12-01"))
	if err := s.Replace(ctx, "", nil, at); !errors.Is(err, ErrEmptyRead) {
		t.Fatalf("err = %v", err)
	}
	if got := ids(t, s); !same(got, []int64{1}) {
		t.Fatalf("got %v", got)
	}
}

func TestReadsAreRemembered(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	if w, err := s.LastRead(ctx); err != nil || !w.IsZero() {
		t.Fatalf("never read, yet %v, %v", w, err)
	}
	replace(t, s, "", act(1, "2026-12-01"))
	if err := s.Replace(ctx, "2027-01-01", nil, at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	whole, _ := s.LastWhole(ctx)
	last, _ := s.LastRead(ctx)
	if !whole.Equal(at) || !last.Equal(at.Add(time.Hour)) {
		t.Fatalf("whole %v, last %v", whole, last)
	}
}

func TestAnotherSchemaIsEmptied(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s := open(t, path)
	replace(t, s, "", act(1, "2026-12-01"))
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s = open(t, path)
	if got := ids(t, s); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	if w, _ := s.LastWhole(ctx); !w.IsZero() {
		t.Fatal("an emptied store remembers a whole read")
	}
}

func TestAnActivityComesBackWhole(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	want := garmin.Activity{ID: 7, Type: "running", Listed: "2027-01-09", Local: "2027-01-09T09:00:00",
		Start: time.Date(2027, 1, 9, 14, 0, 0, 0, time.UTC), Metres: 5000, Seconds: 1500, Race: true, Name: "Harvest Moon 5K"}
	if err := s.Replace(context.Background(), "", []garmin.Activity{want}, want.Start); err != nil {
		t.Fatal(err)
	}
	got, err := s.Activities(context.Background())
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, %v\nwant %+v", got, err, want)
	}
}
