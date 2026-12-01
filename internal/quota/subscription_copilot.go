package quota

import "strings"

func resolveCopilotSubscription(result any) *SubscriptionInfo {
	var payload *CopilotQuotaPayload
	switch value := result.(type) {
	case CopilotResult:
		payload = value.Quota
	case *CopilotResult:
		if value != nil {
			payload = value.Quota
		}
	}
	if payload == nil {
		return nil
	}
	var canonicalPlan string
	switch strings.ToLower(strings.TrimSpace(payload.CopilotPlan)) {
	case "free", "free_limited":
		canonicalPlan = "free"
	case "individual":
		canonicalPlan = "pro"
	case "individual_pro":
		canonicalPlan = "pro-plus"
	case "individual_max":
		canonicalPlan = "max"
	case "business":
		canonicalPlan = "business"
	case "enterprise":
		canonicalPlan = "enterprise"
	default:
		return nil
	}
	return &SubscriptionInfo{Provider: "copilot", Plan: canonicalPlan}
}
