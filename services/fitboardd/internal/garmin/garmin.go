// Package garmin reads the owner's activities from Garmin's Personal API.
// It is the only package that knows Garmin's addresses, field names and
// labels (ADR-0001).
package garmin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is where the Personal API answers.
	DefaultBaseURL = "https://personal.connectapi.garmin.com"

	tokenPath    = "/personalapitoken-service/personal-api/personal-api-key/token"
	listPath     = "/activitylist-service/activities/search/activities"
	activityPath = "/activity-service/activity/"

	multiSport = "multi_sport"
	pageSize   = 100
	// maxPages stops a list that never ends. It is fifty thousand activities.
	maxPages = 500
	maxBody  = 32 << 20
	// renewBefore is how long before its end a token is no longer used.
	renewBefore = time.Hour
)

// Activity is one activity, or one leg of a multisport activity.
type Activity struct {
	ID   int64
	Type string // Garmin's label, such as "running" or "treadmill_running"
	// Listed is the local date Garmin lists the activity under. A leg has
	// that of the activity it belongs to, which can be the day before its own.
	Listed string // YYYY-MM-DD
	// Local is the start by the clock where it happened, and Start is the
	// same moment in UTC.
	Local   string // YYYY-MM-DDTHH:MM:SS
	Start   time.Time
	Metres  float64 // 0 when Garmin has no distance
	Seconds float64
	// Race is whether the owner gave it the event type "Race" in Garmin
	// Connect, and Name is what it is called there. A leg has neither: they
	// are the whole activity's.
	Race bool
	Name string
}

// StatusError is an answer from Garmin other than success. It never carries
// the key, the token or the body.
type StatusError struct {
	Code       int
	Path       string
	RetryAfter time.Duration // 0 when Garmin did not say
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("garmin answered %d to %s", e.Code, e.Path)
}

// Client asks Garmin. It is not safe for use by several goroutines.
type Client struct {
	BaseURL string
	HTTP    *http.Client
	Now     func() time.Time
	// Pause is waited between requests, so that a full read is not a burst.
	Pause time.Duration

	key     string
	token   string
	expires time.Time
	asked   bool
}

// New returns a client for the holder of key.
func New(key string) *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
		Now:     time.Now,
		Pause:   300 * time.Millisecond,
		key:     strings.TrimSpace(key),
	}
}

type listed struct {
	ID   int64 `json:"activityId"`
	Type struct {
		Key string `json:"typeKey"`
	} `json:"activityType"`
	Event struct {
		Key string `json:"typeKey"`
	} `json:"eventType"`
	Name     string  `json:"activityName"`
	Local    string  `json:"startTimeLocal"`
	GMT      string  `json:"startTimeGMT"`
	Distance float64 `json:"distance"`
	Duration float64 `json:"duration"`
}

type detail struct {
	ID   int64 `json:"activityId"`
	Type struct {
		Key string `json:"typeKey"`
	} `json:"activityTypeDTO"`
	Metadata struct {
		ChildIDs []int64 `json:"childIds"`
	} `json:"metadataDTO"`
	Summary struct {
		Local    string  `json:"startTimeLocal"`
		GMT      string  `json:"startTimeGMT"`
		Distance float64 `json:"distance"`
		Duration float64 `json:"duration"`
	} `json:"summaryDTO"`
}

// Activities returns every activity listed on or after the local date from
// (YYYY-MM-DD), or the whole history when from is empty. A multisport
// activity is followed by its legs, which have the runs and rides in it. Any
// failure fails the whole read: a partial list is never returned.
func (c *Client) Activities(ctx context.Context, from string) ([]Activity, error) {
	var out []Activity
	seen := map[int64]bool{}
	for page := 0; ; page++ {
		if page == maxPages {
			return nil, errors.New("garmin's activity list does not end")
		}
		q := url.Values{"start": {strconv.Itoa(page * pageSize)}, "limit": {strconv.Itoa(pageSize)}}
		if from != "" {
			q.Set("startDate", from)
		}
		var rows []listed
		if err := c.get(ctx, listPath, q, &rows); err != nil {
			return nil, err
		}
		for _, r := range rows {
			// An activity synced during the read moves the others along, so
			// one can be seen on two pages.
			if seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			a, err := activity(r.ID, r.Type.Key, r.Local, r.GMT, r.Distance, r.Duration)
			if err != nil {
				return nil, err
			}
			a.Listed = a.Local[:len("2006-01-02")]
			a.Race, a.Name = r.Event.Key == "race", r.Name
			if a.Type != multiSport {
				out = append(out, a)
				continue
			}
			legs, err := c.legs(ctx, a)
			if err != nil {
				return nil, err
			}
			out = append(out, legs...)
		}
		if len(rows) < pageSize {
			return out, nil
		}
	}
}

// legs returns a multisport activity and then its parts, if Garmin names any.
func (c *Client) legs(ctx context.Context, whole Activity) ([]Activity, error) {
	var d detail
	if err := c.get(ctx, activityPath+strconv.FormatInt(whole.ID, 10), nil, &d); err != nil {
		return nil, err
	}
	out := []Activity{whole}
	for _, id := range d.Metadata.ChildIDs {
		var leg detail
		if err := c.get(ctx, activityPath+strconv.FormatInt(id, 10), nil, &leg); err != nil {
			return nil, err
		}
		s := leg.Summary
		a, err := activity(id, leg.Type.Key, s.Local, s.GMT, s.Distance, s.Duration)
		if err != nil {
			return nil, err
		}
		a.Listed = whole.Listed
		out = append(out, a)
	}
	return out, nil
}

func activity(id int64, kind, local, gmt string, metres, seconds float64) (Activity, error) {
	l, lerr := parseTime(local)
	g, gerr := parseTime(gmt)
	if id == 0 || kind == "" || lerr != nil || gerr != nil {
		return Activity{}, fmt.Errorf("garmin's activity %d lacks a type or a start time", id)
	}
	return Activity{ID: id, Type: kind, Local: l.Format("2006-01-02T15:04:05"), Start: g,
		Metres: metres, Seconds: seconds}, nil
}

// parseTime reads the list's "2026-12-30 16:08:16" and the detail's
// "2024-06-01T14:42:21.0". Neither says its zone.
func parseTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02T15:04:05", strings.Replace(s, " ", "T", 1))
}

func (c *Client) get(ctx context.Context, path string, q url.Values, into any) error {
	if c.token == "" || c.Now().After(c.expires.Add(-renewBefore)) {
		if err := c.renew(ctx); err != nil {
			return err
		}
	}
	body, err := c.do(ctx, http.MethodGet, path, q, "Bearer "+c.token)
	var status *StatusError
	if errors.As(err, &status) && status.Code == http.StatusUnauthorized {
		// A token can stop working before its time. One new one is tried.
		if err := c.renew(ctx); err != nil {
			return err
		}
		body, err = c.do(ctx, http.MethodGet, path, q, "Bearer "+c.token)
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("garmin's answer to %s: %w", path, err)
	}
	return nil
}

func (c *Client) renew(ctx context.Context) error {
	if c.key == "" {
		return errors.New("the Garmin key is empty")
	}
	c.token = ""
	body, err := c.do(ctx, http.MethodPost, tokenPath, nil, "ApiKey "+c.key)
	if err != nil {
		return err
	}
	token := strings.TrimSpace(string(body))
	expires, err := expiry(token)
	if err != nil {
		return err
	}
	c.token, c.expires = token, expires
	return nil
}

// expiry reads when a token ends, from the token itself.
func expiry(token string) (time.Time, error) {
	bad := errors.New("garmin's token does not say when it ends")
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, bad
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, bad
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Exp <= 0 {
		return time.Time{}, bad
	}
	return time.Unix(int64(claims.Exp), 0), nil
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, auth string) ([]byte, error) {
	if c.asked {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.Pause):
		}
	}
	c.asked = true
	u := c.BaseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", "fitboardd")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, &StatusError{Code: res.StatusCode, Path: path, RetryAfter: c.retryAfter(res.Header.Get("Retry-After"))}
	}
	return io.ReadAll(io.LimitReader(res.Body, maxBody))
}

func (c *Client) retryAfter(h string) time.Duration {
	if s, err := strconv.Atoi(h); err == nil && s > 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(h); err == nil {
		return max(0, t.Sub(c.Now()))
	}
	return 0
}

// IsRun says whether Garmin's label is one of its kinds of running. The
// running leg of a multisport activity has the plain one.
func (a Activity) IsRun() bool {
	switch a.Type {
	case "running", "street_running", "track_running", "trail_running", "treadmill_running",
		"indoor_running", "virtual_run", "ultra_run", "obstacle_run":
		return true
	}
	return false
}

// IsRide says whether Garmin's label is one of its kinds of cycling, indoors
// and electric included (ADR-0007).
func (a Activity) IsRide() bool {
	switch a.Type {
	case "cycling", "road_biking", "mountain_biking", "gravel_cycling", "cyclocross", "downhill_biking",
		"enduro_mtb", "track_cycling", "recumbent_cycling", "bmx", "indoor_cycling", "virtual_ride",
		"e_bike_fitness", "e_bike_mountain", "e_enduro_mtb":
		return true
	}
	return false
}
