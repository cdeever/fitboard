package reader

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/store"
)

type source struct {
	asked []string
	err   error
}

func (s *source) Activities(_ context.Context, from string) ([]garmin.Activity, error) {
	s.asked = append(s.asked, from)
	if s.err != nil {
		return nil, s.err
	}
	return []garmin.Activity{{ID: 1, Type: "running", Listed: "2027-01-09", Local: "2027-01-09T08:00:00"}}, nil
}

func setup(t *testing.T) (*Reader, *source, *time.Time) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	src := &source{}
	return &Reader{Source: src, Store: st, Every: 15 * time.Minute, Log: slog.New(slog.DiscardHandler),
		Now: func() time.Time { return now }}, src, &now
}

func (s *source) expect(t *testing.T, want ...string) {
	t.Helper()
	if len(s.asked) != len(want) {
		t.Fatalf("asked %q, want %q", s.asked, want)
	}
	for i := range want {
		if s.asked[i] != want[i] {
			t.Fatalf("asked %q, want %q", s.asked, want)
		}
	}
}

func TestAnEmptyStoreIsFilledThenKeptUp(t *testing.T) {
	r, src, now := setup(t)
	for _, step := range []time.Duration{0, 15 * time.Minute, 24 * time.Hour, 15 * time.Minute} {
		*now = now.Add(step)
		if err := r.Turn(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	src.expect(t, "", "2027-01-03", "", "2027-01-04")
}

func TestAFailedWholeReadDoesNotStopTheRecentOnes(t *testing.T) {
	r, src, now := setup(t)
	if err := r.Turn(context.Background()); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(25 * time.Hour)
	src.err = errors.New("down")
	if err := r.Turn(context.Background()); err == nil {
		t.Fatal("no error")
	}
	src.err = nil
	*now = now.Add(15 * time.Minute)
	r.Turn(context.Background())
	*now = now.Add(time.Hour)
	r.Turn(context.Background())
	src.expect(t, "", "", "2027-01-04", "")
}

func TestGarminIsLeftAloneAsLongAsItAsks(t *testing.T) {
	r, _, _ := setup(t)
	for asked, want := range map[time.Duration]time.Duration{0: 15 * time.Minute, time.Minute: 15 * time.Minute, time.Hour: time.Hour} {
		if got := r.wait(&garmin.StatusError{Code: 429, RetryAfter: asked}); got != want {
			t.Errorf("asked for %v, waits %v", asked, got)
		}
	}
}

func TestRunStops(t *testing.T) {
	r, _, _ := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := r.Run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}
