package sendto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
)

const (
	DefaultAccountsURL = DefaultBaseURL + "Accounts"

	accountsPath      = "Accounts"
	accountLookupPath = "Accounts/Account"
)

type AccountsClient struct {
	client      *Client
	accountsURL string
}
type AccountResponse struct {
	ID string `json:"id"`
}

func NewAccountsClient(client *Client) *AccountsClient {
	return &AccountsClient{
		client:      client,
		accountsURL: accountsPath,
	}
}

func NewAccountsClientWithHTTPClient(httpClient *http.Client, apiKey string) *AccountsClient {
	return NewAccountsClient(NewClient(httpClient, apiKey))
}

func (c *AccountsClient) WithURL(rawURL string) *AccountsClient {
	clone := *c
	clone.accountsURL = rawURL
	return &clone
}

func (c *AccountsClient) Create(ctx context.Context, account any) (*AccountResponse, error) {
	if err := validateAccount(account); err != nil {
		return nil, err
	}

	var response AccountResponse
	if err := c.client.doJSON(ctx, http.MethodPost, c.accountsURL, account, &response); err != nil {
		return nil, fmt.Errorf("sendto: create account: %w", err)
	}

	return &response, nil
}

func (c *AccountsClient) Update(ctx context.Context, id string, account any) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("sendto: account ID is required")
	}

	if err := c.client.doJSON(ctx, http.MethodPatch, joinPath(c.accountsURL, id), account, nil); err != nil {
		return fmt.Errorf("sendto: update account: %w", err)
	}

	return nil
}

func (c *AccountsClient) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if !isValidEmail(email) {
		return false, errors.New("sendto: email must be valid")
	}

	accountURL := c.lookupURL()
	query := accountURL.Query()
	query.Set("email", strings.TrimSpace(email))
	accountURL.RawQuery = query.Encode()

	err := c.client.doJSON(ctx, http.MethodGet, accountURL.String(), nil, nil)
	if err == nil {
		return true, nil
	}
	if IsNotFound(err) {
		return false, nil
	}

	return false, fmt.Errorf("sendto: check account by email: %w", err)
}

func (c *AccountsClient) GetByID(ctx context.Context, id string, result any) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("sendto: account ID is required")
	}
	if result == nil {
		return errors.New("sendto: account result is required")
	}

	accountURL := c.lookupURL()
	query := accountURL.Query()
	query.Set("uuid", strings.TrimSpace(id))
	accountURL.RawQuery = query.Encode()

	if err := c.client.doJSON(ctx, http.MethodGet, accountURL.String(), nil, result); err != nil {
		return fmt.Errorf("sendto: get account by ID: %w", err)
	}

	return nil
}

func (c *AccountsClient) GetById(ctx context.Context, id string, result any) error {
	return c.GetByID(ctx, id, result)
}

func (c *AccountsClient) lookupURL() *url.URL {
	if parsed, err := url.Parse(c.accountsURL); err == nil && parsed.IsAbs() {
		return parsed.ResolveReference(&url.URL{Path: strings.TrimRight(parsed.Path, "/") + "/Account"})
	}

	return &url.URL{Path: accountLookupPath}
}

func validateAccount(account any) error {
	if account == nil {
		return errors.New("sendto: account is required")
	}

	var payload struct {
		Email string `json:"email"`
	}
	body, err := json.Marshal(account)
	if err != nil {
		return fmt.Errorf("sendto: encode account for validation: %w", err)
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("sendto: decode account for validation: %w", err)
	}
	if !isValidEmail(payload.Email) {
		return errors.New("sendto: account email must be valid")
	}

	return nil
}

func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return false
	}

	return address.Address == strings.TrimSpace(email)
}

func joinPath(basePath string, parts ...string) string {
	path := strings.TrimRight(basePath, "/")
	for _, part := range parts {
		path += "/" + url.PathEscape(strings.Trim(part, "/"))
	}

	return path
}
