// Fitboardd reads the owner's activities from Garmin, keeps them, works out
// the numbers the display shows, and sends them to it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // a workload may have none

	"github.com/cdeever/fitboard/services/fitboardd/internal/broker"
	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
	"github.com/cdeever/fitboard/services/fitboardd/internal/numbers"
	"github.com/cdeever/fitboard/services/fitboardd/internal/reader"
	"github.com/cdeever/fitboard/services/fitboardd/internal/screen"
	"github.com/cdeever/fitboard/services/fitboardd/internal/store"
	"github.com/cdeever/fitboard/services/fitboardd/internal/tiles"
)

// minEvery keeps a mistyped setting from asking Garmin without pause.
const minEvery = time.Minute

func main() {
	once := flag.Bool("once", false, "read once and exit")
	show := flag.Bool("show", false, "print each screen's numbers from the store, asking Garmin nothing")
	on := flag.String("on", "", "with -show, the numbers as they stood at the end of this day (YYYY-MM-DD)")
	flag.Parse()
	var err error
	if *show {
		err = printNumbers(*on)
	} else {
		err = run(*once)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fitboardd:", err)
		os.Exit(1)
	}
}

// openStore opens the store the settings name.
func openStore() (*store.Store, error) {
	path := os.Getenv("FB_DB")
	if path == "" {
		return nil, errors.New("FB_DB names no file")
	}
	return store.Open(path)
}

// zone is the owner's time zone: the machine's, unless it is set.
func zone() (*time.Location, error) {
	name := os.Getenv("FB_TZ")
	if name == "" {
		return time.Local, nil
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("FB_TZ: %w", err)
	}
	return l, nil
}

func printNumbers(on string) error {
	tz, err := zone()
	if err != nil {
		return err
	}
	now := time.Now().In(tz)
	if on != "" {
		day, err := time.ParseInLocation(time.DateOnly, on, tz)
		if err != nil {
			return fmt.Errorf("-on: %w", err)
		}
		now = day.AddDate(0, 0, 1).Add(-time.Second)
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	read, err := st.LastRead(ctx)
	if err != nil {
		return err
	}
	if read.IsZero() {
		return errors.New("the store is empty; read Garmin first, with -once")
	}
	activities, err := st.Activities(ctx)
	if err != nil {
		return err
	}
	for _, s := range []struct {
		name, one string
		is        func(garmin.Activity) bool
	}{{"Running", "run", garmin.Activity.IsRun}, {"Biking", "ride", garmin.Activity.IsRide}} {
		n := numbers.At(activities, now, s.is)
		since := "never"
		if n.Ever {
			since = fmt.Sprint(n.DaysSince)
		}
		fmt.Printf("%s, %s\n\n", s.name, now.Format("Monday 2006-01-02 15:04 MST"))
		fmt.Printf("  day    %8.2f mi\n  week   %8.2f mi\n  month  %8.2f mi\n  year   %8.2f mi\n\n", n.Day, n.Week, n.Month, n.Year)
		fmt.Printf("  days since last %-4s  %s\n  active-day streak     %d\n\n", s.one, since, n.Streak)
	}
	fmt.Printf("Tiles%19s %8s %8s %8s\n\n", "days since", "week", "month", "year")
	for _, p := range tiles.Pages {
		for _, t := range p {
			n := t.At(activities, now)
			since := "never"
			if n.Ever {
				since = fmt.Sprint(n.DaysSince)
			}
			fmt.Printf("  %-14s %7s %8.1f %8.1f %8.1f %-6s %s\n", t.Name, since, n.Week, n.Month, n.Year, t.Unit, t.LastRace(activities, now))
		}
		fmt.Println()
	}
	fmt.Printf("Garmin last read %s\n", read.In(tz).Format("2006-01-02 15:04 MST"))
	return nil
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
	every := 15 * time.Minute
	if v := os.Getenv("FB_POLL"); v != "" {
		if every, err = time.ParseDuration(v); err != nil {
			return fmt.Errorf("FB_POLL: %w", err)
		}
		if every < minEvery {
			return fmt.Errorf("FB_POLL is %v; the least is %v", every, minEvery)
		}
	}
	tz, err := zone()
	if err != nil {
		return err
	}
	to, err := broker.FromEnv()
	if err != nil {
		return err
	}
	st, err := openStore()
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
	if to == nil {
		slog.Info("no broker is set; the numbers are kept and not sent")
	} else {
		p := screen.New(st, func() time.Time { return time.Now().In(tz) }, slog.Default())
		c, err := broker.Dial(to, p.Wake, slog.Default())
		if err != nil {
			return err
		}
		p.Sender, r.Fresh = c, p.Wake
		var sending sync.WaitGroup
		sending.Go(func() { p.Run(ctx) })
		// In this order at the end: stop, let a send finish, disconnect.
		defer c.Close()
		defer sending.Wait()
		defer stop()
	}
	if err := r.Run(ctx); !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
