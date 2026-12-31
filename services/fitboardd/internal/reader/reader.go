// Package reader keeps the store true to Garmin: recent days often, and the
// whole history once a day.
package reader

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/store"
)

const (
	// recentDays are read again each time, for a watch that syncs late.
	recentDays = 7
	// wholeEvery is how often corrections to older activities are looked for.
	wholeEvery = 24 * time.Hour
	// wholeRetry is waited after a whole read fails.
	wholeRetry = time.Hour
)

// Source is where activities come from.
type Source interface {
	Activities(ctx context.Context, from string) ([]garmin.Activity, error)
}

// Reader copies activities from a Source to a Store.
type Reader struct {
	Source Source
	Store  *store.Store
	Every  time.Duration
	Now    func() time.Time
	Log    *slog.Logger
	// Fresh, if set, is called by Run after each read that succeeds.
	Fresh func()

	wholeTried time.Time
}

// Run reads until ctx ends. A failure is logged, and tried again at the next
// turn, or later if Garmin asked for longer.
func (r *Reader) Run(ctx context.Context) error {
	for {
		wait := r.Every
		if err := r.Turn(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			wait = r.wait(err)
			r.Log.Error("reading garmin failed", "err", err, "next_in", wait.String())
		} else if r.Fresh != nil {
			r.Fresh()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (r *Reader) wait(err error) time.Duration {
	var status *garmin.StatusError
	if errors.As(err, &status) {
		return max(r.Every, status.RetryAfter)
	}
	return r.Every
}

// Turn reads once: the whole history when it is due, and otherwise the
// recent days.
func (r *Reader) Turn(ctx context.Context) error {
	now := r.Now()
	whole, err := r.Store.LastWhole(ctx)
	if err != nil {
		return err
	}
	if whole.IsZero() {
		return r.read(ctx, "")
	}
	if now.Sub(whole) >= wholeEvery && now.Sub(r.wholeTried) >= wholeRetry {
		r.wholeTried = now
		return r.read(ctx, "")
	}
	return r.read(ctx, now.AddDate(0, 0, -recentDays).Format("2006-01-02"))
}

func (r *Reader) read(ctx context.Context, from string) error {
	at := r.Now()
	activities, err := r.Source.Activities(ctx, from)
	if err != nil {
		return err
	}
	if err := r.Store.Replace(ctx, from, activities, at); err != nil {
		return err
	}
	r.Log.Info("read garmin", "from", from, "activities", len(activities))
	return nil
}
