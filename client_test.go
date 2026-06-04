package sendto

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/cs-sendto/sendto-sdk-go/internal/testutil"
)

func TestAccountsCreateUsesBaseURLAndHeaders(t *testing.T) {
	t.Parallel()

	server := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want %s", r.Method, http.MethodPost)
		}
		if r.URL.Path != "/plataform/api/v1/Accounts" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "App test-key" {
			t.Fatalf("authorization = %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("content-type = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AccountResponse{ID: "acc_123"})
	}))

	client, err := New("test-key", WithBaseURL(server.URL+"/plataform/api/v1/"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	response, err := client.Accounts.Create(context.Background(), struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}{
		Name:  "Jane",
		Email: "jane@example.com",
	})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}
	if response.ID != "acc_123" {
		t.Fatalf("id = %q", response.ID)
	}
}

func TestAccountsCreateValidatesEmail(t *testing.T) {
	t.Parallel()

	client, err := New("test-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	tests := []struct {
		name  string
		email string
	}{
		{name: "empty", email: ""},
		{name: "invalid", email: "not-an-email"},
		{name: "missing domain", email: "jane@"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := client.Accounts.Create(context.Background(), struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			}{
				Name:  "Jane",
				Email: tt.email,
			})
			if err == nil {
				t.Fatal("error is nil")
			}
			if got := err.Error(); got != "sendto: account email must be valid" {
				t.Fatalf("error = %q", got)
			}
		})
	}
}

func TestAccountsExistsByEmailReturnsFalseOnNotFound(t *testing.T) {
	t.Parallel()

	server := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/Accounts/Account" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("email"); got != "jane@example.com" {
			t.Fatalf("email query = %q", got)
		}

		http.Error(w, "missing", http.StatusNotFound)
	}))

	client, err := New("test-key", WithBaseURL(server.URL+"/api/"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	exists, err := client.Accounts.ExistsByEmail(context.Background(), "jane@example.com")
	if err != nil {
		t.Fatalf("exists by email: %v", err)
	}
	if exists {
		t.Fatal("exists = true, want false")
	}
}

func TestAccountsGetByIDMapsIntoResult(t *testing.T) {
	t.Parallel()

	server := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/Accounts/Account" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("uuid"); got != "acc_123" {
			t.Fatalf("uuid query = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":  "Jane",
			"email": "jane@example.com",
		})
	}))

	client, err := New("test-key", WithBaseURL(server.URL+"/api/"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	var account struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := client.Accounts.GetByID(context.Background(), "acc_123", &account); err != nil {
		t.Fatalf("get by ID: %v", err)
	}
	if account.Name != "Jane" || account.Email != "jane@example.com" {
		t.Fatalf("account = %+v", account)
	}
}

func TestAgentsChatUsesCustomURL(t *testing.T) {
	t.Parallel()

	server := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/custom/agents/chat" {
			t.Fatalf("path = %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AIAgentResponse{Success: true, Content: "ok"})
	}))

	agents := NewAgentsClientWithHTTPClient(server.Client(), "test-key", server.URL+"/custom/agents/chat")

	response, err := agents.Chat(context.Background(), AIAgentRequest{Prompt: "hello"})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if !response.Success || response.Content != "ok" {
		t.Fatalf("response = %+v", response)
	}
}

func TestHTTPErrorIsTyped(t *testing.T) {
	t.Parallel()

	server := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code":        "NOT_FOUND",
			"identifier":  "Account",
			"description": "Account was not found",
		})
	}))

	client, err := New("test-key", WithBaseURL(server.URL+"/"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	err = client.doJSON(context.Background(), http.MethodGet, "missing", nil, nil)
	if err == nil {
		t.Fatal("error is nil")
	}
	if !IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false", err)
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *Error", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("status code = %d", apiErr.StatusCode)
	}
	if apiErr.Message != "Account was not found" {
		t.Fatalf("message = %q", apiErr.Message)
	}
	if !strings.Contains(err.Error(), "Account was not found") {
		t.Fatalf("error = %q", err.Error())
	}
	if !strings.Contains(apiErr.Body, `"description":"Account was not found"`) {
		t.Fatalf("body = %q", apiErr.Body)
	}
}
