package statuspage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"downradar.info/backend/internal/adapters"
)

func TestStatuspageFetch(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "statuspage_v2.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/summary.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("empty User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	adapter := NewStatuspage(srv.Client())
	rep, err := adapter.Fetch(context.Background(), adapters.Target{
		Slug: "strava", URL: srv.URL, Kind: KindStatuspage,
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}

	if rep.Global != adapters.HealthDegraded {
		t.Errorf("Global = %q, want %q", rep.Global, adapters.HealthDegraded)
	}

	if len(rep.Components) != 4 {
		t.Fatalf("components = %d, want 4 (group rows excluded)", len(rep.Components))
	}

	byName := map[string]adapters.ComponentStatus{}
	for _, c := range rep.Components {
		byName[c.Name] = c
	}
	cases := map[string]adapters.Health{
		"Mobile applications": adapters.HealthOK,
		"Strava.com":          adapters.HealthDegraded,
		"API":                 adapters.HealthPartial,
		"Something New":       adapters.HealthUnknown,
	}
	for name, want := range cases {
		got, ok := byName[name]
		if !ok {
			t.Errorf("component %q missing", name)
			continue
		}
		if got.Status != want {
			t.Errorf("%s: status = %q, want %q", name, got.Status, want)
		}
	}

	if !rep.IncidentsAuthoritative {
		t.Error("a Statuspage report must be authoritative for open incidents")
	}
	if len(rep.Incidents) != 2 {
		t.Fatalf("incidents = %d, want 2", len(rep.Incidents))
	}
	if rep.Incidents[0].ResolvedAt != nil {
		t.Error("first incident should be unresolved")
	}
	if rep.Incidents[1].ResolvedAt == nil {
		t.Error("second incident should be resolved")
	}

	if rep.SourceUpdatedAt.IsZero() {
		t.Error("SourceUpdatedAt is zero")
	}
	if rep.FetchedAt.IsZero() {
		t.Error("FetchedAt is zero")
	}
}

func TestStatuspageInclude(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "statuspage_v2.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	adapter := NewStatuspage(srv.Client())
	rep, err := adapter.Fetch(context.Background(), adapters.Target{
		Slug: "strava", URL: srv.URL, Kind: KindStatuspage,
		Include: []string{"api", "STRAVA.COM"},
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(rep.Components) != 2 {
		t.Fatalf("components = %d, want 2", len(rep.Components))
	}
}

func TestStatuspageRejectsNonStatuspage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"hello":"world"}`))
	}))
	defer srv.Close()

	adapter := NewStatuspage(srv.Client())
	if _, err := adapter.Fetch(context.Background(), adapters.Target{URL: srv.URL}); err == nil {
		t.Fatal("expected error because page.id is empty")
	}
}

func TestStatuspageHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	adapter := NewStatuspage(srv.Client())
	rep, err := adapter.Fetch(context.Background(), adapters.Target{URL: srv.URL})
	if err == nil {
		t.Fatal("expected error on HTTP 429")
	}
	if rep.HTTPStatus != http.StatusTooManyRequests {
		t.Errorf("HTTPStatus = %d, want 429", rep.HTTPStatus)
	}
	if rep.RetryAfter != 2*time.Minute {
		t.Errorf("RetryAfter = %v, want the 2m the page asked for", rep.RetryAfter)
	}
}

func TestStatuspageLatestIncidentUpdate(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "elastic_summary.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	rep, err := NewStatuspage(srv.Client()).Fetch(context.Background(), adapters.Target{
		Slug: "elastic", URL: srv.URL, Kind: KindStatuspage,
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(rep.Incidents) != 1 {
		t.Fatalf("incidents = %d, want 1", len(rep.Incidents))
	}
	inc := rep.Incidents[0]
	if inc.Name != "Connectivity disruption for AWS Bahrain (me-south-1)" || inc.Impact != "major" {
		t.Errorf("incident = %q / %q", inc.Name, inc.Impact)
	}
	if !strings.HasPrefix(inc.LatestUpdate, "Update — Incident ongoing. AWS Bahrain") {
		t.Errorf("LatestUpdate = %q", inc.LatestUpdate)
	}
	if !strings.Contains(inc.LatestUpdate, "\n\nAssume the region is unavailable") {
		t.Error("paragraph breaks were lost")
	}
	want := time.Date(2026, 9, 21, 15, 21, 45, 779000000, time.UTC)
	if inc.LatestUpdateAt == nil || !inc.LatestUpdateAt.Equal(want) {
		t.Errorf("LatestUpdateAt = %v, want %v", inc.LatestUpdateAt, want)
	}
}

func TestStatuspageLatestUpdatePicksNewestByTime(t *testing.T) {
	body := `{"page":{"id":"p1"},"status":{"indicator":"minor","description":"x"},"components":[],"incidents":[{
		"id":"i1","name":"n","status":"investigating","impact":"minor",
		"created_at":"2026-01-01T00:00:00Z","shortlink":"https://stspg.io/x",
		"incident_updates":[
			{"body":"older","created_at":"2026-01-01T01:00:00Z","display_at":"2026-01-01T01:00:00Z"},
			{"body":"<p>newest &amp; <b>best</b></p><p>second</p>","created_at":"2026-01-01T03:00:00Z","display_at":"2026-01-01T03:00:00Z"},
			{"body":"middle","created_at":"2026-01-01T02:00:00Z","display_at":"2026-01-01T02:00:00Z"}]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	rep, err := NewStatuspage(srv.Client()).Fetch(context.Background(), adapters.Target{
		Slug: "x", URL: srv.URL, Kind: KindStatuspage,
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got, want := rep.Incidents[0].LatestUpdate, "newest & best\nsecond"; got != want {
		t.Errorf("LatestUpdate = %q, want %q", got, want)
	}
}

func TestPlainTextCapsLength(t *testing.T) {
	got := plainText(strings.Repeat("a", maxUpdateRunes+50))
	if n := len([]rune(got)); n != maxUpdateRunes+1 {
		t.Errorf("runes = %d, want %d", n, maxUpdateRunes+1)
	}
}

// Twilio's page reports times with a Pacific offset and can list an incident
// with no updates yet; neither should break the banner data.
func TestStatuspageIncidentOffsetsAndNoUpdates(t *testing.T) {
	body := `{"page":{"id":"p1"},"status":{"indicator":"minor","description":"x"},"components":[],"incidents":[
		{"id":"a","name":"with offset","status":"identified","impact":"minor","created_at":"2026-11-30T05:45:49.962-08:00",
		 "incident_updates":[{"body":"text","created_at":"2026-12-06T22:32:22.417-08:00","display_at":"2026-12-06T22:32:22.417-08:00"}]},
		{"id":"b","name":"no updates","status":"investigating","impact":"minor","created_at":"2026-12-01T00:00:00Z","incident_updates":[]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	rep, err := NewStatuspage(srv.Client()).Fetch(context.Background(), adapters.Target{
		Slug: "x", URL: srv.URL, Kind: KindStatuspage,
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := time.Date(2026, 12, 7, 6, 32, 22, 417000000, time.UTC)
	if at := rep.Incidents[0].LatestUpdateAt; at == nil || !at.Equal(want) || at.Location() != time.UTC {
		t.Errorf("LatestUpdateAt = %v, want %v in UTC", at, want)
	}
	if rep.Incidents[1].LatestUpdate != "" || rep.Incidents[1].LatestUpdateAt != nil {
		t.Errorf("incident without updates carries %q / %v", rep.Incidents[1].LatestUpdate, rep.Incidents[1].LatestUpdateAt)
	}
}
