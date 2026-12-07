package store

import (
	"context"
	"testing"
	"time"

	"downradar.info/backend/internal/adapters"
)

func TestApplyReportUsesTheComponentChangeTime(t *testing.T) {
	st := integrationStore(t)
	ctx := context.Background()
	id := testService(t, st, "zz-test-component-time")

	sourceTime := time.Date(2026, 10, 28, 3, 11, 0, 0, time.UTC)
	rep := adapters.Report{
		Global:    adapters.HealthOK,
		FetchedAt: time.Now().UTC(),
		Components: []adapters.ComponentStatus{{
			SourceID: "c1", Name: "Web", Position: 1,
			Status: adapters.HealthOK, ChangedAt: sourceTime,
		}},
	}
	if _, err := st.ApplyReport(ctx, id, rep); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}

	var componentAt time.Time
	err := st.pool.QueryRow(ctx, `
		select cs.changed_at
		from component_state cs
		join components c on c.id = cs.component_id
		where c.service_id = $1 and c.source_id = 'c1'`, id).Scan(&componentAt)
	if err != nil {
		t.Fatalf("read component_state: %v", err)
	}
	if !componentAt.Equal(sourceTime) {
		t.Errorf("component changed_at = %s, want %s", componentAt, sourceTime)
	}

	var eventAt, sourceChangedAt time.Time
	err = st.pool.QueryRow(ctx, `
		select changed_at, source_changed_at
		from status_events
		where service_id = $1 and component_id is not null
		order by id desc limit 1`, id).Scan(&eventAt, &sourceChangedAt)
	if err != nil {
		t.Fatalf("read status_event: %v", err)
	}
	if !eventAt.Equal(sourceTime) {
		t.Errorf("event changed_at = %s, want %s", eventAt, sourceTime)
	}
	if !sourceChangedAt.Equal(sourceTime) {
		t.Errorf("event source_changed_at = %s, want %s", sourceChangedAt, sourceTime)
	}
}

func TestApplyReportResolvesIncidentsTheFeedNoLongerListsOnlyWhenAuthoritative(t *testing.T) {
	st := integrationStore(t)
	ctx := context.Background()
	id := testService(t, st, "zz-test-incident-resolve")

	started := time.Date(2026, 10, 20, 8, 0, 0, 0, time.UTC)
	open := func(sourceID string) adapters.Incident {
		return adapters.Incident{SourceID: sourceID, Name: sourceID, Status: "investigating", StartedAt: started}
	}
	report := func(authoritative bool, incs ...adapters.Incident) adapters.Report {
		return adapters.Report{
			Global: adapters.HealthOK, FetchedAt: time.Now().UTC(),
			Incidents: incs, IncidentsAuthoritative: authoritative,
		}
	}
	state := func() map[string]string {
		rows, err := st.pool.Query(ctx, `
			select source_id, case when resolved_at is null then 'open' else 'resolved' end
			from incidents where service_id = $1`, id)
		if err != nil {
			t.Fatalf("read incidents: %v", err)
		}
		defer rows.Close()
		got := map[string]string{}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				t.Fatalf("scan: %v", err)
			}
			got[k] = v
		}
		return got
	}

	if _, err := st.ApplyReport(ctx, id, report(true, open("a"), open("b"))); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}

	// A feed that is not authoritative says nothing about the rows it omits.
	if _, err := st.ApplyReport(ctx, id, report(false, open("a"))); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}
	if got := state(); got["a"] != "open" || got["b"] != "open" {
		t.Fatalf("non-authoritative report changed incidents: %v", got)
	}

	// An authoritative feed that dropped "b" has resolved it, and "a" stays open.
	if _, err := st.ApplyReport(ctx, id, report(true, open("a"))); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}
	if got := state(); got["a"] != "open" || got["b"] != "resolved" {
		t.Fatalf("incidents = %v, want a open and b resolved", got)
	}

	// An authoritative feed with no incidents resolves everything that was open.
	if _, err := st.ApplyReport(ctx, id, report(true)); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}
	if got := state(); got["a"] != "resolved" || got["b"] != "resolved" {
		t.Fatalf("incidents = %v, want both resolved", got)
	}
}

func TestIncidentLatestUpdateRoundTrips(t *testing.T) {
	st := integrationStore(t)
	ctx := context.Background()
	slug := "zz-test-incident-update"
	id := testService(t, st, slug)

	at := time.Date(2026, 12, 6, 22, 32, 22, 0, time.UTC)
	rep := adapters.Report{
		Global: adapters.HealthOK, FetchedAt: time.Now().UTC(),
		Incidents: []adapters.Incident{{
			SourceID: "i1", Name: "n", Status: "identified", Impact: "minor",
			StartedAt: at.Add(-time.Hour), LatestUpdate: "first line\n\nsecond", LatestUpdateAt: &at,
		}, {
			SourceID: "i2", Name: "no update", Status: "investigating", StartedAt: at.Add(-2 * time.Hour),
		}},
	}
	if _, err := st.ApplyReport(ctx, id, rep); err != nil {
		t.Fatalf("ApplyReport: %v", err)
	}
	detail, err := st.GetVendor(ctx, slug, Public())
	if err != nil {
		t.Fatalf("GetVendor: %v", err)
	}
	if len(detail.Incidents) != 2 {
		t.Fatalf("incidents = %d, want 2", len(detail.Incidents))
	}
	i1, i2 := detail.Incidents[0], detail.Incidents[1]
	if i1.LatestUpdate != "first line\n\nsecond" || i1.LatestUpdateAt == nil || !i1.LatestUpdateAt.Equal(at) {
		t.Errorf("incident with update = %q / %v", i1.LatestUpdate, i1.LatestUpdateAt)
	}
	if i2.LatestUpdate != "" || i2.LatestUpdateAt != nil {
		t.Errorf("incident without update = %q / %v", i2.LatestUpdate, i2.LatestUpdateAt)
	}
}
