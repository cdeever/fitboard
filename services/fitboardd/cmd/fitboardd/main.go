// Fitboardd reads the owner's activities from Garmin and keeps them.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/reader"
	"github.com/cdeever/fitboard/services/fitboardd/internal/store"
)

// minEvery keeps a mistyped setting from asking Garmin without pause.
const minEvery = time.Minute

func main() {
	once := flag.Bool("once", false, "read once and exit")
	flag.Parse()
	if err := run(*once); err != nil {
		fmt.Fprintln(os.Stderr, "fitboardd:", err)
		os.Exit(1)
	}
}

func run(once bool) error {
	keyFile := os.Getenv("FB_GARMIN_KEY_FILE")
	if keyFile == "" {
		return errors.New("FB_GARMIN_KEY_FILE names no file")
	}
	key, err := os.ReadFile(keyFile)
	if err != nil {
		return err
	}
	path := os.Getenv("FB_DB")
	if path == "" {
		return errors.New("FB_DB names no file")
	}
	every := 15 * time.Minute
	if v := os.Getenv("FB_POLL"); v != "" {
		if every, err = time.ParseDuration(v); err != nil {
			return fmt.Errorf("FB_POLL: %w", err)
		}
		if every < minEvery {
			return fmt.Errorf("FB_POLL is %v; the least is %v", every, minEvery)
		}
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	r := &reader.Reader{Source: garmin.New(string(key)), Store: st, Every: every, Now: time.Now, Log: slog.Default()}
	if once {
		return r.Turn(ctx)
	}
	if err := r.Run(ctx); !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
