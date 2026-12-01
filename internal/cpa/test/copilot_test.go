package cpa_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cpa-usage-keeper/internal/cpa"
)

func TestFetchCopilotGitHubTokenSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v8/management/credentials/download" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("name"); got != "copilot-123.json" {
			t.Fatalf("unexpected name query %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer management-secret" {
			t.Fatalf("unexpected auth header %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"type":"copilot","access_token":"inference-secret","refresh_token":"gho_Test.Token_123~"}`))
	}))
	defer server.Close()

	client := cpa.NewClient(server.URL, "management-secret", 2*time.Second, false)
	token, err := client.FetchCopilotGitHubToken(context.Background(), " copilot-123.json ")
	if err != nil {
		t.Fatalf("FetchCopilotGitHubToken returned error: %v", err)
	}
	if token != "gho_Test.Token_123~" {
		t.Fatalf("expected refresh_token, got %q", token)
	}
}

func TestFetchCopilotGitHubTokenValidationAndErrorSanitization(t *testing.T) {
	client := cpa.NewClient("http://127.0.0.1:0", "management-secret", time.Second, false)
	if _, err := client.FetchCopilotGitHubToken(context.Background(), "   "); err == nil || !strings.Contains(err.Error(), "not downloadable") {
		t.Fatalf("expected not downloadable error, got %v", err)
	}

	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"wrong type", http.StatusOK, `{"type":"codex","refresh_token":"gho_secret_body"}`},
		{"missing refresh token even with access token", http.StatusOK, `{"type":"copilot","access_token":"inference-secret-body"}`},
		{"invalid token whitespace", http.StatusOK, `{"type":"copilot","refresh_token":"gho_secret with space"}`},
		{"invalid token character", http.StatusOK, `{"type":"copilot","refresh_token":"gho_secret$bad"}`},
		{"invalid json", http.StatusOK, `{"type":"copilot","refresh_token":"gho_secret_truncated"`},
		{"http error", http.StatusInternalServerError, `{"secret":"gho_leaked_error_body"}`},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			c := cpa.NewClient(server.URL, "management-secret", 2*time.Second, false)
			_, err := c.FetchCopilotGitHubToken(context.Background(), "copilot.json")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			for _, secret := range []string{"gho_", "inference-secret-body", "leaked_error_body", "truncated"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("error leaked sensitive body snippet %q: %v", secret, err)
				}
			}
		})
	}
}

func TestFetchCopilotGitHubTokenCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := cpa.NewClient(server.URL, "management-secret", 2*time.Second, false)
	_, err := client.FetchCopilotGitHubToken(ctx, "copilot.json")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
