package quota

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"cpa-usage-keeper/internal/cpa/dto/apicall"
	"cpa-usage-keeper/internal/timeutil"
)

const (
	copilotQuotaURL  = "https://api.github.com/copilot_internal/user"
	copilotUserAgent = "copilot/1.0.117"
)

type copilotCredentialReader interface {
	FetchCopilotGitHubToken(context.Context, string) (string, error)
}

type copilotProvider struct {
	caller ManagementAPICaller
}

func NewCopilotProvider(caller ManagementAPICaller) ProviderHandler {
	return copilotProvider{caller: caller}
}

func (p copilotProvider) Check(ctx context.Context, input ProviderInput) (ProviderOutput, error) {
	identity := input.Identity
	// runtime-only 无磁盘路径，不能借同名文件下载凭证。
	if identity.FileName == nil || strings.TrimSpace(*identity.FileName) == "" || identity.FilePath == nil || strings.TrimSpace(*identity.FilePath) == "" {
		return ProviderOutput{}, fmt.Errorf("Copilot credential is not downloadable")
	}
	reader, ok := p.caller.(copilotCredentialReader)
	if !ok {
		return ProviderOutput{}, fmt.Errorf("Copilot credential reader is unavailable")
	}
	token, err := reader.FetchCopilotGitHubToken(ctx, *identity.FileName)
	if err != nil {
		return ProviderOutput{}, err
	}
	// GitHub OAuth refresh_token 仅用于固定官方额度端点，不暴露给普通错误文本。
	response, err := p.caller.CallManagementAPI(ctx, apicall.Request{
		AuthIndex: identity.Identity,
		Method:    "GET",
		URL:       copilotQuotaURL,
		Header: map[string]string{
			"Authorization": "Bearer " + token,
			"User-Agent":    copilotUserAgent,
			"Accept":        "application/json",
		},
	})
	if err != nil {
		if ctx.Err() != nil {
			return ProviderOutput{}, ctx.Err()
		}
		return ProviderOutput{}, fmt.Errorf("Copilot quota request failed")
	}
	if response != nil && (response.StatusCode < 200 || response.StatusCode >= 300) {
		return ProviderOutput{}, ProviderHTTPError{StatusCode: response.StatusCode}
	}
	payload, err := parseCopilotQuotaPayload(response)
	if err != nil {
		return ProviderOutput{}, err
	}
	return ProviderOutput{Provider: "copilot", Result: CopilotResult{Quota: payload}}, nil
}

func parseCopilotQuotaPayload(response *apicall.Response) (*CopilotQuotaPayload, error) {
	object, err := parseResponseObject(response)
	if err != nil {
		return nil, fmt.Errorf("Copilot quota is unavailable")
	}
	premium := objectField(objectField(object, "quota_snapshots", "quotaSnapshots"), "premium_interactions", "premiumInteractions")
	if premium == nil || boolField(premium, "unlimited") {
		return nil, fmt.Errorf("Copilot quota is unavailable")
	}
	percentRemaining, ok := copilotPercentField(premium, "percent_remaining", "percentRemaining")
	if !ok {
		return nil, fmt.Errorf("Copilot quota is unavailable")
	}
	return &CopilotQuotaPayload{
		CopilotPlan:  stringField(object, "copilot_plan", "copilotPlan"),
		QuotaResetAt: parseCopilotResetAt(object),
		PremiumInteractions: &CopilotQuotaSnapshot{
			PercentRemaining: percentRemaining,
			QuotaRemaining:   copilotAmountPtrField(premium, "quota_remaining", "quotaRemaining"),
			Entitlement:      copilotAmountPtrField(premium, "entitlement"),
		},
	}, nil
}

func copilotPercentField(object map[string]json.RawMessage, keys ...string) (float64, bool) {
	value, ok := floatValue(object, keys...)
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
		return 0, false
	}
	return value, true
}

func copilotAmountPtrField(object map[string]json.RawMessage, keys ...string) *float64 {
	value, ok := floatValue(object, keys...)
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return nil
	}
	return &value
}

func parseCopilotResetAt(object map[string]json.RawMessage) string {
	for _, key := range []string{"quota_reset_date_utc", "quotaResetDateUtc", "quota_reset_date", "quotaResetDate"} {
		raw := stringField(object, key)
		if raw == "" {
			continue
		}
		if parsed, err := timeutil.ParseStorageTime(raw); err == nil && !parsed.IsZero() {
			return timeutil.FormatStorageTime(parsed)
		}
		if parsed, err := time.Parse("2006-01-02", raw); err == nil && !parsed.IsZero() {
			return timeutil.FormatStorageTime(parsed)
		}
	}
	return ""
}
