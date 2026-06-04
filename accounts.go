package sendto

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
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

type Account struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	MobilePhone string `json:"mobilePhone,omitempty"`
	Bio         string `json:"bio,omitempty"`

	Mentoring   string `json:"cf_mentoring,omitempty"`
	MentoringID string `json:"cf_mentoring_id,omitempty"`
	Newsletter  bool   `json:"cf_newsletter"`
}

type AccountUpdate struct {
	PaymentStatus string `json:"cf_payment_status"`
	PaymentLog    string `json:"cf_payment_log"`
	PaymentDate   string `json:"cf_payment_date,omitempty"`
}

type AccountGet struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	MobilePhone string `json:"mobilePhone,omitempty"`
	Bio         string `json:"bio,omitempty"`

	CustomFields AccountCustomFields `json:"customFields,omitempty"`
}

type AccountCustomFields struct {
	Mentoring     string `json:"cf_mentoring,omitempty"`
	MentoringID   string `json:"cf_mentoring_id,omitempty"`
	PaymentStatus string `json:"cf_payment_status,omitempty"`
	PaymentLog    string `json:"cf_payment_log,omitempty"`
	Newsletter    bool   `json:"cf_newsletter,omitempty"`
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

func (c *AccountsClient) Create(ctx context.Context, account Account) (*AccountResponse, error) {
	if err := validateAccount(account); err != nil {
		return nil, err
	}

	var response AccountResponse
	if err := c.client.doJSON(ctx, http.MethodPost, c.accountsURL, account, &response); err != nil {
		return nil, fmt.Errorf("sendto: create account: %w", err)
	}

	return &response, nil
}

func (c *AccountsClient) Update(ctx context.Context, id string, account AccountUpdate) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("sendto: account ID is required")
	}
	if account.PaymentDate == "" {
		account.PaymentDate = time.Now().UTC().Format(time.RFC3339)
	}

	if err := c.client.doJSON(ctx, http.MethodPatch, joinPath(c.accountsURL, id), account, nil); err != nil {
		return fmt.Errorf("sendto: update account: %w", err)
	}

	return nil
}

func (c *AccountsClient) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if strings.TrimSpace(email) == "" {
		return false, errors.New("sendto: email is required")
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

func (c *AccountsClient) GetByID(ctx context.Context, id string) (*AccountGet, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("sendto: account ID is required")
	}

	accountURL := c.lookupURL()
	query := accountURL.Query()
	query.Set("uuid", strings.TrimSpace(id))
	accountURL.RawQuery = query.Encode()

	var response AccountGet
	if err := c.client.doJSON(ctx, http.MethodGet, accountURL.String(), nil, &response); err != nil {
		return nil, fmt.Errorf("sendto: get account by ID: %w", err)
	}

	return &response, nil
}

func (c *AccountsClient) GetById(ctx context.Context, id string) (*AccountGet, error) {
	return c.GetByID(ctx, id)
}

func (c *AccountsClient) lookupURL() *url.URL {
	if parsed, err := url.Parse(c.accountsURL); err == nil && parsed.IsAbs() {
		return parsed.ResolveReference(&url.URL{Path: strings.TrimRight(parsed.Path, "/") + "/Account"})
	}

	return &url.URL{Path: accountLookupPath}
}

func validateAccount(account Account) error {
	if strings.TrimSpace(account.Name) == "" {
		return errors.New("sendto: account name is required")
	}
	if strings.TrimSpace(account.Email) == "" {
		return errors.New("sendto: account email is required")
	}

	return nil
}

func joinPath(basePath string, parts ...string) string {
	path := strings.TrimRight(basePath, "/")
	for _, part := range parts {
		path += "/" + url.PathEscape(strings.Trim(part, "/"))
	}

	return path
}
