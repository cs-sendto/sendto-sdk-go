package sendto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.sendto.com.br/plataform/api/v1/"

	defaultTimeout       = 30 * time.Second
	maxResponseBodyBytes = 1 << 20
)

var ErrMissingAPIKey = errors.New("sendto: API key is required")

type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    *url.URL

	Accounts *AccountsClient
	Agents   *AgentsClient
}

type Option func(*Client) error

func New(apiKey string, opts ...Option) (*Client, error) {
	return newClient(nil, apiKey, opts...)
}

func NewClient(httpClient *http.Client, apiKey string, opts ...Option) *Client {
	client, err := newClient(httpClient, apiKey, opts...)
	if err != nil {
		panic(err)
	}

	return client
}

func NewClientWithOptions(apiKey string, opts ...Option) (*Client, error) {
	return newClient(nil, apiKey, opts...)
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) error {
		if httpClient == nil {
			return errors.New("sendto: HTTP client cannot be nil")
		}

		c.httpClient = httpClient
		return nil
	}
}

func WithBaseURL(rawURL string) Option {
	return func(c *Client) error {
		baseURL, err := parseBaseURL(rawURL)
		if err != nil {
			return err
		}

		c.baseURL = baseURL
		return nil
	}
}

type Error struct {
	StatusCode int
	Status     string
	Message    string
	Body       string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("sendto: request failed with status %s: %s", e.Status, e.Message)
	}
	if e.Body != "" {
		return fmt.Sprintf("sendto: request failed with status %s: %s", e.Status, e.Body)
	}

	if e.Status != "" {
		return fmt.Sprintf("sendto: request failed with status %s", e.Status)
	}

	return fmt.Sprintf("sendto: request failed with status %d", e.StatusCode)
}

func (e *Error) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

func IsNotFound(err error) bool {
	var apiErr *Error
	return errors.As(err, &apiErr) && apiErr.IsNotFound()
}

func newClient(httpClient *http.Client, apiKey string, opts ...Option) (*Client, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	baseURL, err := parseBaseURL(DefaultBaseURL)
	if err != nil {
		return nil, err
	}

	client := &Client{
		httpClient: httpClient,
		apiKey:     strings.TrimSpace(apiKey),
		baseURL:    baseURL,
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(client); err != nil {
			return nil, err
		}
	}

	client.Accounts = NewAccountsClient(client)
	client.Agents = NewAgentsClient(client)

	return client, nil
}

func (c *Client) doJSON(ctx context.Context, method, requestPath string, payload any, result any) error {
	if strings.TrimSpace(c.apiKey) == "" {
		return ErrMissingAPIKey
	}
	if ctx == nil {
		return errors.New("sendto: context cannot be nil")
	}

	requestURL, err := c.resolveURL(requestPath)
	if err != nil {
		return err
	}

	var body io.Reader
	if payload != nil {
		requestBody, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("sendto: encode request: %w", err)
		}
		body = bytes.NewReader(requestBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return fmt.Errorf("sendto: create request: %w", err)
	}
	c.setDefaultHeaders(req)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sendto: send request: %w", err)
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return err
	}

	if result == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return fmt.Errorf("sendto: read response: %w", err)
	}
	if len(responseBody) == 0 {
		return nil
	}

	if err := json.Unmarshal(responseBody, result); err != nil {
		return fmt.Errorf("sendto: decode response: %w", err)
	}

	return nil
}

func (c *Client) resolveURL(requestPath string) (string, error) {
	if requestPath == "" {
		return "", errors.New("sendto: request path cannot be empty")
	}

	parsed, err := url.Parse(requestPath)
	if err != nil {
		return "", fmt.Errorf("sendto: parse request path: %w", err)
	}
	if parsed.IsAbs() {
		return parsed.String(), nil
	}

	baseURL := *c.baseURL
	parsed.Path = strings.TrimLeft(parsed.Path, "/")
	return baseURL.ResolveReference(parsed).String(), nil
}

func (c *Client) setDefaultHeaders(req *http.Request) {
	req.Header.Set("Authorization", "App "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "sendto-sdk-go")
}

func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return fmt.Errorf("sendto: read error response: %w", err)
	}

	body := strings.TrimSpace(string(responseBody))
	return &Error{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Message:    errorMessage(responseBody),
		Body:       body,
	}
}

func errorMessage(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return strings.TrimSpace(string(body))
	}

	return strings.TrimSpace(messageFromValue(payload))
}

func messageFromValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []any:
		messages := make([]string, 0, len(typed))
		for _, item := range typed {
			if message := messageFromValue(item); message != "" {
				messages = append(messages, message)
			}
		}

		return strings.Join(messages, "; ")
	case map[string]any:
		for _, key := range []string{"description", "message", "error", "detail", "details", "title"} {
			if message := messageFromValue(typed[key]); message != "" {
				return message
			}
		}

		messages := make([]string, 0, len(typed))
		for key, item := range typed {
			if message := messageFromValue(item); message != "" {
				messages = append(messages, fmt.Sprintf("%s: %s", key, message))
			}
		}

		return strings.Join(messages, "; ")
	default:
		return ""
	}
}

func parseBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("sendto: base URL cannot be empty")
	}

	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("sendto: parse base URL: %w", err)
	}
	if !baseURL.IsAbs() {
		return nil, errors.New("sendto: base URL must be absolute")
	}
	if !strings.HasSuffix(baseURL.Path, "/") {
		baseURL.Path += "/"
	}

	return baseURL, nil
}
