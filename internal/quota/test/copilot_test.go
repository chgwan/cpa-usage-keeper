package test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"cpa-usage-keeper/internal/cpa/dto/apicall"
	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/quota"
	"cpa-usage-keeper/internal/timeutil"
)

type copilotTestCaller struct {
	recordingManagementCaller
	token        string
	tokenErr     error
	apiCallErr   error
	tokenFetched []string
}

func (c *copilotTestCaller) FetchCopilotGitHubToken(_ context.Context, name string) (string, error) {
	c.tokenFetched = append(c.tokenFetched, name)
	if c.tokenErr != nil {
		return "", c.tokenErr
	}
	return c.token, nil
}

func (c *copilotTestCaller) CallManagementAPI(ctx context.Context, request apicall.Request) (*apicall.Response, error) {
	c.requests = append(c.requests, request)
	if c.apiCallErr != nil {
		return nil, c.apiCallErr
	}
	if len(c.responses) == 0 {
		return &apicall.Response{StatusCode: 200}, nil
	}
	response := c.responses[0]
	c.responses = c.responses[1:]
	return response, nil
}

func copilotIdentity() entities.UsageIdentity {
	return entities.UsageIdentity{
		Identity: "copilot-auth",
		Name:     "copilot-user",
		Provider: "copilot",
		Type:     "copilot",
		AuthType: entities.UsageIdentityAuthTypeCredential,
		FileName: stringPtr("copilot-123.json"),
		FilePath: stringPtr("/data/auths/copilot-123.json"),
	}
}

func TestCopilotProviderCheckAndNormalize(t *testing.T) {
	body := `{"login":"octocat","copilot_plan":"individual_pro","quota_reset_date_utc":"2026-12-01T00:00:00Z","quota_snapshots":{"premium_interactions":{"quota_remaining":1150.9,"remaining":1150,"entitlement":20000,"percent_remaining":5.7,"unlimited":false}}}`
	caller := &copilotTestCaller{
		token:                     "gho_test_oauth_token",
		recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(200, body)}},
	}
	provider := quota.NewCopilotProvider(caller)

	output, err := provider.Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if output.Provider != "copilot" {
		t.Fatalf("expected copilot provider, got %q", output.Provider)
	}
	if len(caller.tokenFetched) != 1 || caller.tokenFetched[0] != "copilot-123.json" {
		t.Fatalf("unexpected token fetch calls: %+v", caller.tokenFetched)
	}
	if len(caller.requests) != 1 {
		t.Fatalf("expected 1 api-call request, got %d", len(caller.requests))
	}
	req := caller.requests[0]
	if req.AuthIndex != "copilot-auth" || req.Method != "GET" || req.URL != "https://api.github.com/copilot_internal/user" {
		t.Fatalf("unexpected api-call request: %+v", req)
	}
	if req.Header["Authorization"] != "Bearer gho_test_oauth_token" || req.Header["User-Agent"] != "copilot/1.0.117" || req.Header["Accept"] != "application/json" {
		t.Fatalf("unexpected api-call headers: %+v", req.Header)
	}

	encoded, err := json.Marshal(output.Result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if strings.Contains(string(encoded), "octocat") {
		t.Fatalf("expected login PII to be omitted from CopilotResult, got %s", string(encoded))
	}

	rows := quota.NormalizeQuotaRows(output)
	if len(rows) != 1 {
		t.Fatalf("expected 1 normalized row, got %+v", rows)
	}
	row := rows[0]
	if row.Key != "premium_interactions" || row.Label != "Monthly" || row.Scope != "summary" || row.Metric != "premium_interactions" {
		t.Fatalf("unexpected row metadata: %+v", row)
	}
	if row.RemainingFraction == nil || math.Abs(*row.RemainingFraction-0.057) > 1e-9 {
		t.Fatalf("unexpected remainingFraction: %+v", row.RemainingFraction)
	}
	if row.Remaining == nil || *row.Remaining != 1150.9 || row.Limit == nil || *row.Limit != 20000 || row.Used == nil || math.Abs(*row.Used-18849.1) > 1e-9 {
		t.Fatalf("unexpected counts: %+v", row)
	}
	if row.Allowed == nil || !*row.Allowed || row.LimitReached == nil || *row.LimitReached {
		t.Fatalf("unexpected allowed/limitReached flags: %+v", row)
	}
	wantReset := timeutil.FormatStorageTime(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if row.ResetAt != wantReset {
		t.Fatalf("unexpected resetAt %q, want %q", row.ResetAt, wantReset)
	}
}

func TestCopilotProviderResetDateOnlyFallback(t *testing.T) {
	body := `{"copilot_plan":"individual","quota_reset_date":"2026-12-01","quota_snapshots":{"premium_interactions":{"percent_remaining":" 12.5 "}}}`
	caller := &copilotTestCaller{
		token:                     "gho_test_oauth_token",
		recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(200, body)}},
	}
	output, err := quota.NewCopilotProvider(caller).Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	rows := quota.NormalizeQuotaRows(output)
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %+v", rows)
	}
	wantReset := timeutil.FormatStorageTime(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if rows[0].ResetAt != wantReset {
		t.Fatalf("unexpected date-only resetAt %q, want %q", rows[0].ResetAt, wantReset)
	}
	if rows[0].Remaining != nil || rows[0].Limit != nil || rows[0].Used != nil {
		t.Fatalf("expected percentage-only row to omit counts, got %+v", rows[0])
	}
}

func TestCopilotProviderPercentageOnlyAndZeroQuotas(t *testing.T) {
	for _, tc := range []struct {
		name             string
		premiumJSON      string
		wantRemainingPct float64
		wantCounts       bool
		wantLimitReached bool
	}{
		{
			name:             "zero percent and zero counts",
			premiumJSON:      `{"percent_remaining":0,"quota_remaining":0,"entitlement":300}`,
			wantRemainingPct: 0,
			wantCounts:       true,
			wantLimitReached: true,
		},
		{
			name:             "positive percent with zero quota_remaining",
			premiumJSON:      `{"percent_remaining":"0.5","quota_remaining":"0","entitlement":"100"}`,
			wantRemainingPct: 0.5,
			wantCounts:       true,
			wantLimitReached: false,
		},
		{
			name:             "null quota_remaining does not fall back to remaining",
			premiumJSON:      `{"percent_remaining":25,"quota_remaining":null,"remaining":50,"entitlement":200}`,
			wantRemainingPct: 25,
			wantCounts:       false,
			wantLimitReached: false,
		},
		{
			name:             "zero entitlement omits counts",
			premiumJSON:      `{"percent_remaining":" 0 ","quota_remaining":"0","entitlement":"0"}`,
			wantRemainingPct: 0,
			wantCounts:       false,
			wantLimitReached: true,
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"quota_snapshots":{"premium_interactions":%s}}`, tc.premiumJSON)
			caller := &copilotTestCaller{
				token:                     "gho_test_oauth_token",
				recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(200, body)}},
			}
			output, err := quota.NewCopilotProvider(caller).Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
			if err != nil {
				t.Fatalf("Check returned error: %v", err)
			}
			rows := quota.NormalizeQuotaRows(output)
			if len(rows) != 1 {
				t.Fatalf("expected 1 row, got %+v", rows)
			}
			row := rows[0]
			if row.RemainingFraction == nil || math.Abs(*row.RemainingFraction*100-tc.wantRemainingPct) > 1e-9 {
				t.Fatalf("unexpected remainingFraction: %+v", row.RemainingFraction)
			}
			if row.LimitReached == nil || *row.LimitReached != tc.wantLimitReached {
				t.Fatalf("limitReached=%v, want %v", row.LimitReached, tc.wantLimitReached)
			}
			if row.Allowed == nil || *row.Allowed != !tc.wantLimitReached {
				t.Fatalf("allowed=%v, want %v", row.Allowed, !tc.wantLimitReached)
			}
			hasCounts := row.Remaining != nil || row.Limit != nil || row.Used != nil
			if hasCounts != tc.wantCounts {
				t.Fatalf("hasCounts=%t, want %t (row=%+v)", hasCounts, tc.wantCounts, row)
			}
		})
	}
}

func TestCopilotProviderRejectsUnlimitedAndInvalidPayloads(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"missing snapshots", `{"copilot_plan":"individual"}`},
		{"empty premium", `{"quota_snapshots":{"premium_interactions":{}}}`},
		{"unlimited", `{"quota_snapshots":{"premium_interactions":{"unlimited":true,"percent_remaining":100}}}`},
		{"null percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":null}}}`},
		{"bool percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":false}}}`},
		{"blank string percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":" "}}}`},
		{"NaN string percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":"NaN"}}}`},
		{"negative percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":-1}}}`},
		{"over 100 percent", `{"quota_snapshots":{"premium_interactions":{"percent_remaining":101}}}`},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			caller := &copilotTestCaller{
				token:                     "gho_test_oauth_token",
				recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(200, tc.body)}},
			}
			_, err := quota.NewCopilotProvider(caller).Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestCopilotSubscriptionMapping(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"free", "free"},
		{"free_limited", "free"},
		{"individual", "pro"},
		{"individual_pro", "pro-plus"},
		{"individual_max", "max"},
		{"business", "business"},
		{"enterprise", "enterprise"},
		{"unknown_tier", ""},
		{"", ""},
	} {
		sub := quota.NormalizeSubscription(quota.ProviderOutput{
			Provider: "copilot",
			Result:   quota.CopilotResult{Quota: &quota.CopilotQuotaPayload{CopilotPlan: tc.raw}},
		})
		if tc.want == "" {
			if sub != nil {
				t.Fatalf("plan %q: expected nil subscription, got %+v", tc.raw, sub)
			}
			continue
		}
		if sub == nil || sub.Provider != "copilot" || sub.Plan != tc.want {
			t.Fatalf("plan %q: got %+v, want %q", tc.raw, sub, tc.want)
		}
	}
}

func TestCopilotProviderRuntimeOnlyAndErrorSanitization(t *testing.T) {
	for _, identity := range []entities.UsageIdentity{
		{Identity: "copilot-runtime", Provider: "copilot", Type: "copilot", FileName: stringPtr("copilot.json"), FilePath: nil},
		{Identity: "copilot-noname", Provider: "copilot", Type: "copilot", FileName: stringPtr(" "), FilePath: stringPtr("/data/copilot.json")},
	} {
		caller := &copilotTestCaller{token: "gho_never_used"}
		_, err := quota.NewCopilotProvider(caller).Check(context.Background(), quota.ProviderInput{Identity: identity})
		if err == nil || len(caller.tokenFetched) != 0 || len(caller.requests) != 0 {
			t.Fatalf("expected immediate failure without caller invocations, got err=%v fetched=%v reqs=%v", err, caller.tokenFetched, caller.requests)
		}
	}

	transportCaller := &copilotTestCaller{
		token:      "gho_secret_token",
		apiCallErr: errors.New("failed with bearer gho_secret_token"),
	}
	_, err := quota.NewCopilotProvider(transportCaller).Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
	if err == nil || strings.Contains(err.Error(), "gho_secret_token") {
		t.Fatalf("expected sanitized transport error, got %v", err)
	}

	for _, status := range []int{401, 402} {
		httpCaller := &copilotTestCaller{
			token:                     "gho_secret_token",
			recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(status, `{"message":"gho_secret_token leaked"}`)}},
		}
		_, err := quota.NewCopilotProvider(httpCaller).Check(context.Background(), quota.ProviderInput{Identity: copilotIdentity()})
		var httpErr quota.ProviderHTTPError
		if !errors.As(err, &httpErr) || httpErr.StatusCode != status {
			t.Fatalf("expected ProviderHTTPError(%d), got %v", status, err)
		}
		if strings.Contains(err.Error(), "gho_secret_token") || strings.Contains(err.Error(), "leaked") {
			t.Fatalf("HTTP error leaked body/token: %v", err)
		}
	}
}

func TestCopilotServiceCheckAndInspectionIntegration(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		body       string
		wantStatus quota.InspectionResultStatus
		wantPlan   string
	}{
		{
			name:       "normal with 0.5 percent and 0 quota_remaining",
			statusCode: 200,
			body:       `{"copilot_plan":"individual_pro","quota_snapshots":{"premium_interactions":{"percent_remaining":0.5,"quota_remaining":0,"entitlement":100}}}`,
			wantStatus: quota.InspectionResultStatusNormal,
			wantPlan:   "pro-plus",
		},
		{
			name:       "limit reached at 0 percent",
			statusCode: 200,
			body:       `{"copilot_plan":"individual","quota_snapshots":{"premium_interactions":{"percent_remaining":0,"quota_remaining":0,"entitlement":300}}}`,
			wantStatus: quota.InspectionResultStatusLimitReached,
			wantPlan:   "pro",
		},
		{
			name:       "unauthorized 401",
			statusCode: 401,
			body:       `{"message":"Bad credentials"}`,
			wantStatus: quota.InspectionResultStatusUnauthorized401,
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			db := openQuotaTestDB(t)
			seedUsageIdentity(t, db, copilotIdentity())
			caller := &copilotTestCaller{
				token:                     "gho_test_oauth_token",
				recordingManagementCaller: recordingManagementCaller{responses: []*apicall.Response{quotaAPIResponse(tc.statusCode, tc.body)}},
			}
			service := quota.NewServiceWithOptions(db, caller, quota.ServiceOptions{QuotaUpstreamResponsesEnabled: true})
			t.Cleanup(service.StopRefreshTasks)

			status, err := service.StartInspection(context.Background())
			if err != nil {
				t.Fatalf("StartInspection error: %v", err)
			}
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				status, err = service.GetInspectionStatus(context.Background())
				if err != nil {
					t.Fatalf("GetInspectionStatus error: %v", err)
				}
				if !status.Running && len(status.Results) == 1 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if status.Running || len(status.Results) != 1 {
				t.Fatalf("inspection did not finish cleanly: %+v", status)
			}
			if status.Results[0].Status != tc.wantStatus {
				t.Fatalf("inspection status=%q, want %q", status.Results[0].Status, tc.wantStatus)
			}
			if tc.wantPlan != "" {
				cache, err := service.GetCachedQuota(context.Background(), quota.CacheRequest{AuthIndexes: []string{"copilot-auth"}})
				if err != nil || len(cache.Items) != 1 || cache.Items[0].Quota == nil {
					t.Fatalf("unexpected cache: %+v err=%v", cache, err)
				}
				sub := cache.Items[0].Quota.Subscription
				if sub == nil || sub.Provider != "copilot" || sub.Plan != tc.wantPlan {
					t.Fatalf("unexpected cached subscription: %+v", sub)
				}
				if len(cache.Items[0].UpstreamResponses) != 1 {
					t.Fatalf("expected 1 upstream response snapshot, got %d", len(cache.Items[0].UpstreamResponses))
				}
			}
		})
	}
}
