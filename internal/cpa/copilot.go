package cpa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var copilotGitHubTokenPattern = regexp.MustCompile("^[A-Za-z0-9._~-]+$")

// FetchCopilotGitHubToken 只返回请求 Copilot 额度所需的 GitHub OAuth refresh_token；凭证正文不进入缓存、响应或错误。
func (c *Client) FetchCopilotGitHubToken(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("Copilot credential is not downloadable")
	}
	var object map[string]json.RawMessage
	_, _, err := c.doManagementJSONRequest(ctx, cpaManagementCredentialsDownloadEndpoint+"?name="+url.QueryEscape(name), &object, "Copilot credential")
	if err != nil || object == nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("Copilot credential is unavailable")
	}
	var credType string
	if err := json.Unmarshal(object["type"], &credType); err != nil || !strings.EqualFold(strings.TrimSpace(credType), "copilot") {
		return "", fmt.Errorf("Copilot credential has no valid GitHub token")
	}
	var token string
	if err := json.Unmarshal(object["refresh_token"], &token); err != nil || !copilotGitHubTokenPattern.MatchString(token) {
		return "", fmt.Errorf("Copilot credential has no valid GitHub token")
	}
	return token, nil
}
