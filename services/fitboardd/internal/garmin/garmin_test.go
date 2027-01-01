package garmin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)

// fake is a Garmin of made-up activities.
type fake struct {
	list    []map[string]any
	details map[string]any
	tokens  int
	from    string
	// refuse is a token no longer taken; answer overrides the list's answer.
	refuse string
	answer func(w http.ResponseWriter, start int) bool
}

func row(id int, kind, local, gmt string, metres any) map[string]any {
	return map[string]any{"activityId": id, "activityType": map[string]any{"typeKey": kind},
		"startTimeLocal": local, "startTimeGMT": gmt, "distance": metres, "duration": 60.5}
}

func leg(id int, kind, at string, metres float64) map[string]any {
	return map[string]any{"activityId": id, "activityTypeDTO": map[string]any{"typeKey": kind},
		"metadataDTO": map[string]any{},
		"summaryDTO":  map[string]any{"startTimeLocal": at, "startTimeGMT": at, "distance": metres, "duration": 10}}
}

func (f *fake) client(t *testing.T) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			if r.Method != http.MethodPost || r.Header.Get("Authorization") != "ApiKey secret-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			f.tokens++
			claims := fmt.Sprintf(`{"exp":%d}`, now.Add(24*time.Hour).Unix())
			fmt.Fprintf(w, "h.%s.%d\n", base64.RawURLEncoding.EncodeToString([]byte(claims)), f.tokens)
			return
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer h.") || (f.refuse != "" && strings.HasSuffix(auth, f.refuse)) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if id, ok := strings.CutPrefix(r.URL.Path, activityPath); ok {
			d, ok := f.details[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(d)
			return
		}
		f.from = r.URL.Query().Get("startDate")
		start, _ := strconv.Atoi(r.URL.Query().Get("start"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if f.answer != nil && f.answer(w, start) {
			return
		}
		end := min(start+limit, len(f.list))
		json.NewEncoder(w).Encode(f.list[min(start, end):end])
	}))
	t.Cleanup(srv.Close)
	c := New(" secret-key\n")
	c.BaseURL, c.Pause, c.Now = srv.URL, 0, func() time.Time { return now }
	return c
}

func TestAnActivityIsRead(t *testing.T) {
	f := &fake{list: []map[string]any{
		row(1, "treadmill_running", "2027-01-09 20:30:00", "2027-01-10 01:30:00", 5000.5),
		row(2, "strength_training", "2027-01-08 07:00:00", "2027-01-08 12:00:00", nil),
	}}
	got, err := f.client(t).Activities(context.Background(), "2027-01-03")
	if err != nil {
		t.Fatal(err)
	}
	want := Activity{ID: 1, Type: "treadmill_running", Listed: "2027-01-09", Local: "2027-01-09T20:30:00",
		Start: time.Date(2027, 1, 10, 1, 30, 0, 0, time.UTC), Metres: 5000.5, Seconds: 60.5}
	if len(got) != 2 || got[0] != want {
		t.Fatalf("got %+v", got)
	}
	if got[1].Metres != 0 {
		t.Errorf("no distance read as %v", got[1].Metres)
	}
	if f.from != "2027-01-03" {
		t.Errorf("asked from %q", f.from)
	}
}

func TestEveryPageIsReadAndNoActivityTwice(t *testing.T) {
	f := &fake{}
	for i := range 250 {
		f.list = append(f.list, row(1000-i, "running", "2026-06-01 08:00:00", "2026-06-01 12:00:00", 1.0))
	}
	f.answer = func(w http.ResponseWriter, start int) bool {
		if start == 100 { // synced after the first page was read
			f.list = append([]map[string]any{row(2000, "running", "2026-06-02 08:00:00", "2026-06-02 12:00:00", 1.0)}, f.list...)
		}
		return false
	}
	got, err := f.client(t).Activities(context.Background(), "")
	if err != nil || len(got) != 250 {
		t.Fatalf("%d activities, %v", len(got), err)
	}
	if f.from != "" {
		t.Errorf("the whole history was asked from %q", f.from)
	}
	if f.tokens != 1 {
		t.Errorf("%d tokens for one read", f.tokens)
	}
}

func TestAMultisportActivityIsFollowedByItsLegs(t *testing.T) {
	f := &fake{
		list: []map[string]any{row(10, "multi_sport", "2026-06-01 23:00:00", "2026-06-02 03:00:00", 26000.0)},
		details: map[string]any{
			"10": map[string]any{"metadataDTO": map[string]any{"childIds": []int{11, 12}}},
			"11": leg(11, "cycling", "2026-06-01T23:00:00.0", 20000),
			"12": leg(12, "running", "2026-06-02T00:10:00.0", 5000),
		},
	}
	got, err := f.client(t).Activities(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Type != "multi_sport" || got[1].Type != "cycling" || got[2].Type != "running" || got[2].Metres != 5000 {
		t.Fatalf("got %+v", got)
	}
	if got[2].Listed != "2026-06-01" || got[2].Local != "2026-06-02T00:10:00" {
		t.Errorf("the run is listed %s and started %s", got[2].Listed, got[2].Local)
	}
}

func TestAMultisportActivityWithoutLegsIsKept(t *testing.T) {
	f := &fake{
		list:    []map[string]any{row(10, "multi_sport", "2026-06-01 08:00:00", "2026-06-01 12:00:00", 9.0)},
		details: map[string]any{"10": map[string]any{}},
	}
	got, err := f.client(t).Activities(context.Background(), "")
	if err != nil || len(got) != 1 || got[0].ID != 10 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestATokenIsRenewed(t *testing.T) {
	f := &fake{}
	c := f.client(t)
	read := func() {
		t.Helper()
		if _, err := c.Activities(context.Background(), ""); err != nil {
			t.Fatal(err)
		}
	}
	read()
	read()
	if f.tokens != 1 {
		t.Fatalf("%d tokens, want the first used again", f.tokens)
	}
	c.Now = func() time.Time { return now.Add(23*time.Hour + time.Minute) }
	read()
	if f.tokens != 2 {
		t.Fatalf("%d tokens, want a new one near the end of the first", f.tokens)
	}
	c.Now = func() time.Time { return now }
	f.refuse = ".2"
	read()
	if f.tokens != 3 {
		t.Fatalf("%d tokens, want a new one when the last is refused", f.tokens)
	}
}

func TestAFailureFailsTheWholeRead(t *testing.T) {
	f := &fake{}
	for i := range 150 {
		f.list = append(f.list, row(i+1, "running", "2026-06-01 08:00:00", "2026-06-01 12:00:00", 1.0))
	}
	f.answer = func(w http.ResponseWriter, start int) bool {
		if start == 0 {
			return false
		}
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
		return true
	}
	got, err := f.client(t).Activities(context.Background(), "")
	var status *StatusError
	if got != nil || !errors.As(err, &status) || status.Code != 429 || status.RetryAfter != 2*time.Minute {
		t.Fatalf("got %d activities, %v", len(got), err)
	}
}

func TestAWrongKeyIsNotShown(t *testing.T) {
	c := (&fake{}).client(t)
	c.key = "wrong-key"
	_, err := c.Activities(context.Background(), "")
	if err == nil || strings.Contains(err.Error(), "wrong-key") {
		t.Fatalf("err = %v", err)
	}
}

func TestAnActivityWithoutAStartIsAnError(t *testing.T) {
	f := &fake{list: []map[string]any{row(1, "running", "", "", 1.0)}}
	if _, err := f.client(t).Activities(context.Background(), ""); err == nil {
		t.Fatal("no error")
	}
}

func TestWhatIsARun(t *testing.T) {
	for kind, want := range map[string]bool{"running": true, "treadmill_running": true, "trail_running": true,
		"walking": false, "cycling": false, "multi_sport": false, "transition_v2": false} {
		if got := (Activity{Type: kind}).IsRun(); got != want {
			t.Errorf("%s: %v", kind, got)
		}
	}
}

func TestWhatIsARide(t *testing.T) {
	for kind, want := range map[string]bool{"cycling": true, "indoor_cycling": true, "mountain_biking": true,
		"road_biking": true, "virtual_ride": true, "running": false, "transition_v2": false, "motorcycling": false} {
		if got := (Activity{Type: kind}).IsRide(); got != want {
			t.Errorf("%s: %v", kind, got)
		}
	}
}

func TestEveryRunAndRideHasASport(t *testing.T) {
	runs := map[Sport]bool{Run: true, TrailRun: true, Treadmill: true}
	rides := map[Sport]bool{Bike: true, MTB: true, BikeIndoor: true}
	for kind, sport := range sports {
		a := Activity{Type: kind}
		if a.IsRun() != runs[sport] || a.IsRide() != rides[sport] {
			t.Errorf("%s is %s; IsRun %v, IsRide %v", kind, sport, a.IsRun(), a.IsRide())
		}
	}
	if s := (Activity{Type: "walking"}).Sport(); s != "" {
		t.Errorf("walking is %q", s)
	}
}

func TestARaceIsMarked(t *testing.T) {
	race := row(1, "running", "2027-01-01 11:00:00", "2027-01-01 16:00:00", 5000.0)
	race["eventType"], race["activityName"] = map[string]any{"typeKey": "race"}, "Harvest Moon 5K"
	other := row(2, "running", "2026-12-31 11:00:00", "2026-12-31 16:00:00", 5000.0)
	other["eventType"], other["activityName"] = map[string]any{"typeKey": "uncategorized"}, "Town Running"
	none := row(3, "running", "2026-12-30 11:00:00", "2026-12-30 16:00:00", 5000.0)
	none["eventType"] = nil
	got, err := (&fake{list: []map[string]any{race, other, none}}).client(t).Activities(context.Background(), "")
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if !got[0].Race || got[0].Name != "Harvest Moon 5K" || got[1].Race || got[2].Race {
		t.Errorf("got %+v", got)
	}
}
