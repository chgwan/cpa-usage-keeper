package test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	api "cpa-usage-keeper/internal/api"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/repository"
	"cpa-usage-keeper/internal/service"
)

func TestUsageEventsLiveFiltersMatchListAndCheckpointUnmatchedIDs(t *testing.T) {
	db := openAPITestDatabase(t)
	now := time.Now()
	if err := repository.SyncCPAAPIKeys(db, []string{"sk-live-keep", "sk-live-other"}, now); err != nil {
		t.Fatal(err)
	}
	liveTestInsert(t, db, []entities.UsageEvent{
		{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-a", AuthType: "oauth", Failed: true},
		{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-b", AuthType: "oauth", Failed: true},
		{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-other", Model: "match", AuthIndex: "identity-a", AuthType: "oauth", Failed: true},
		{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-a", AuthType: "oauth", Failed: false},
		{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-a", AuthType: "apikey", Failed: true},
		{Timestamp: now.Add(-25 * time.Hour), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-a", AuthType: "oauth", Failed: true},
	})
	notifier := service.NewUsageEventsNotifier()
	provider := service.NewUsageService(db, emptyPricingCatalogForTest())
	keys := service.NewCPAAPIKeyService(db)
	router := api.NewRouter(nil, nil, provider, nil, api.AuthConfig{}, nil, "", api.OptionalProviders{UsageEventsLive: notifier, CPAAPIKeys: keys})
	server := httptest.NewServer(router)
	defer server.Close()
	query := "?range=24h&page_size=20&cursor_mode=true&api_key_id=1&model=match&source=identity-a&auth_type=1&result=failed"
	listed := serveAPIGet(router, "/api/v1/usage/events"+query)
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	var list struct {
		Events []map[string]any `json:"events"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	resp, reader := liveTestConnect(t, &http.Client{Timeout: 5 * time.Second}, server.URL+"/api/v1/usage/events/live"+query, nil)
	defer resp.Body.Close()
	snap := liveTestReadKind(t, reader, "snapshot")
	liveEvents, _ := json.Marshal(snap.data["events"])
	listEvents, _ := json.Marshal(list.Events)
	if len(list.Events) != 1 || string(liveEvents) != string(listEvents) || strings.Contains(string(liveEvents), "sk-live-keep") {
		t.Fatalf("live/list filter or redaction mismatch: live=%s list=%s", liveEvents, listEvents)
	}
	unmatched := liveTestInsert(t, db, []entities.UsageEvent{{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "other", AuthIndex: "identity-a", AuthType: "oauth", Failed: true}})
	notifier.NotifyUsageEventsCommitted(unmatched)
	for {
		frame := readLiveTestFrame(t, reader)
		if frame.kind == "append" {
			t.Fatalf("unmatched event sent as append: %+v", frame)
		}
		if frame.kind == "checkpoint" {
			break
		}
	}
	matched := liveTestInsert(t, db, []entities.UsageEvent{{Timestamp: now.Add(-time.Minute), APIGroupKey: "sk-live-keep", Model: "match", AuthIndex: "identity-a", AuthType: "oauth", Failed: true}})
	notifier.NotifyUsageEventsCommitted(matched)
	frame := liveTestReadKind(t, reader, "append")
	rows := frame.data["events"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != fmt.Sprint(matched[0].ID) {
		t.Fatalf("filtered checkpoint did not advance to matched event: %+v", frame.data)
	}
}

func TestUsageEventsModelGlobFiltersListExportAndLive(t *testing.T) {
	db := openAPITestDatabase(t)
	now := time.Now()
	liveTestInsert(t, db, []entities.UsageEvent{
		{Timestamp: now.Add(-2 * time.Minute), Model: "claude-opus-5", AuthIndex: "identity-a"},
		{Timestamp: now.Add(-time.Minute), Model: "claude-fable", AuthIndex: "identity-a"},
		{Timestamp: now.Add(-30 * time.Second), Model: "gpt-5", AuthIndex: "identity-a"},
	})
	notifier := service.NewUsageEventsNotifier()
	provider := service.NewUsageService(db, emptyPricingCatalogForTest())
	router := api.NewRouter(nil, nil, provider, nil, api.AuthConfig{}, nil, "", api.OptionalProviders{UsageEventsLive: notifier})
	server := httptest.NewServer(router)
	defer server.Close()

	query := "?range=24h&page_size=20&cursor_mode=true&model=claude-*"
	listed := serveAPIGet(router, "/api/v1/usage/events"+query)
	if listed.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
	}
	var listPayload struct {
		Events     []map[string]any `json:"events"`
		TotalCount int64            `json:"total_count"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &listPayload); err != nil {
		t.Fatal(err)
	}
	if listPayload.TotalCount != 2 || len(listPayload.Events) != 2 {
		t.Fatalf("expected 2 claude-* list events, got total=%d events=%v", listPayload.TotalCount, listPayload.Events)
	}

	exported := serveAPIGet(router, "/api/v1/usage/events/export?range=24h&format=json&model=claude-*")
	if exported.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", exported.Code, exported.Body.String())
	}
	var exportPayload struct {
		Events     []map[string]any `json:"events"`
		TotalCount int64            `json:"total_count"`
	}
	if err := json.Unmarshal(exported.Body.Bytes(), &exportPayload); err != nil {
		t.Fatal(err)
	}
	if exportPayload.TotalCount != 2 || len(exportPayload.Events) != 2 {
		t.Fatalf("expected 2 claude-* export events, got total=%d events=%v", exportPayload.TotalCount, exportPayload.Events)
	}

	resp, reader := liveTestConnect(t, &http.Client{Timeout: 5 * time.Second}, server.URL+"/api/v1/usage/events/live"+query, nil)
	defer resp.Body.Close()
	snap := liveTestReadKind(t, reader, "snapshot")
	snapEvents := snap.data["events"].([]any)
	if len(snapEvents) != 2 {
		t.Fatalf("expected 2 claude-* snapshot events, got %v", snapEvents)
	}

	unmatched := liveTestInsert(t, db, []entities.UsageEvent{{Timestamp: now.Add(-time.Minute), Model: "gpt-5", AuthIndex: "identity-a"}})
	notifier.NotifyUsageEventsCommitted(unmatched)
	for {
		frame := readLiveTestFrame(t, reader)
		if frame.kind == "append" {
			t.Fatalf("unmatched gpt-5 event sent as append: %+v", frame)
		}
		if frame.kind == "checkpoint" {
			break
		}
	}

	matched := liveTestInsert(t, db, []entities.UsageEvent{{Timestamp: now.Add(-time.Minute), Model: "claude-sonnet-5", AuthIndex: "identity-a"}})
	notifier.NotifyUsageEventsCommitted(matched)
	frame := liveTestReadKind(t, reader, "append")
	rows := frame.data["events"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["model"] != "claude-sonnet-5" {
		t.Fatalf("expected live append for claude-sonnet-5, got %+v", frame.data)
	}
}
