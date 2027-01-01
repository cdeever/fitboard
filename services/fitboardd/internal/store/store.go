// Package store keeps the activities in SQLite. They are a copy of Garmin's:
// the file may be deleted at any time, and is filled again (ADR-0002).
// Nothing else writes SQL.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/cdeever/fitboard/services/fitboardd/internal/garmin"
)

// version is the schema's. A file of any other version is emptied.
const version = 2

const schema = `
DROP TABLE IF EXISTS activity;
DROP TABLE IF EXISTS read;
CREATE TABLE activity (
	id      INTEGER PRIMARY KEY,
	type    TEXT NOT NULL,
	listed  TEXT NOT NULL,
	local   TEXT NOT NULL,
	start   INTEGER NOT NULL,
	metres  REAL NOT NULL,
	seconds REAL NOT NULL,
	race    INTEGER NOT NULL,
	name    TEXT NOT NULL
);
CREATE INDEX activity_listed ON activity (listed);
CREATE TABLE read (whole INTEGER PRIMARY KEY, at INTEGER NOT NULL);
`

// ErrEmptyRead is a read of the whole history that found nothing, when there
// were activities before.
var ErrEmptyRead = errors.New("garmin returned no activities at all; those kept were left alone")

// Store is the activities on disk.
type Store struct{ db *sql.DB }

// Open opens the store at path, making it if it is not there.
func Open(path string) (*Store, error) {
	// Made here first, so that only the owner can read it.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db}
	if err := s.prepare(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) prepare() error {
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v == version {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(schema + fmt.Sprintf("PRAGMA user_version = %d;", version)); err != nil {
		return err
	}
	return tx.Commit()
}

// Close closes the store.
func (s *Store) Close() error { return s.db.Close() }

// Replace puts activities in place of every one listed on or after the local
// date from, or of all of them when from is empty. What Garmin no longer has
// goes. It is done whole or not at all.
func (s *Store) Replace(ctx context.Context, from string, activities []garmin.Activity, at time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if from == "" && len(activities) == 0 {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM activity").Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrEmptyRead
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM activity WHERE listed >= ?", from); err != nil {
		return err
	}
	for _, a := range activities {
		// OR REPLACE: one whose date was moved in Garmin may still be here
		// under its old date.
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO activity
			(id, type, listed, local, start, metres, seconds, race, name) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.Type, a.Listed, a.Local, a.Start.Unix(), a.Metres, a.Seconds, a.Race, a.Name); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR REPLACE INTO read (whole, at) VALUES (?, ?)",
		from == "", at.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// Activities returns every activity, oldest first.
func (s *Store) Activities(ctx context.Context) ([]garmin.Activity, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, type, listed, local, start, metres, seconds, race, name FROM activity ORDER BY start, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []garmin.Activity
	for rows.Next() {
		var a garmin.Activity
		var start int64
		if err := rows.Scan(&a.ID, &a.Type, &a.Listed, &a.Local, &start, &a.Metres, &a.Seconds, &a.Race, &a.Name); err != nil {
			return nil, err
		}
		a.Start = time.Unix(start, 0).UTC()
		out = append(out, a)
	}
	return out, rows.Err()
}

// LastRead is when Garmin last answered, and LastWhole when the whole
// history was last read. Either is zero if it never was.
func (s *Store) LastRead(ctx context.Context) (time.Time, error) {
	return s.when(ctx, "SELECT max(at) FROM read")
}

// LastWhole is described with LastRead.
func (s *Store) LastWhole(ctx context.Context) (time.Time, error) {
	return s.when(ctx, "SELECT max(at) FROM read WHERE whole = 1")
}

func (s *Store) when(ctx context.Context, query string) (time.Time, error) {
	var at sql.NullInt64
	if err := s.db.QueryRowContext(ctx, query).Scan(&at); err != nil || !at.Valid {
		return time.Time{}, err
	}
	return time.Unix(at.Int64, 0), nil
}
