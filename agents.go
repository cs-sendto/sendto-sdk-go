package sendto

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	DefaultAIAgentChatURL = DefaultBaseURL + "Agents"

	agentsPath = "Agents"
)

type AgentsClient struct {
	client  *Client
	chatURL string
}

type AIAgentRequest struct {
	Prompt           string               `json:"prompt"`
	Module           string               `json:"module,omitempty"`
	Context          string               `json:"context,omitempty"`
	History          []AIAgentChatHistory `json:"history,omitempty"`
	AutoExecuteTools bool                 `json:"autoExecuteTools,omitempty"`
}

type AIAgentChatHistory struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

type AIAgentResponse struct {
	Content string `json:"content,omitempty"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type AiAgentRequest = AIAgentRequest
type AiAgentChatHistory = AIAgentChatHistory
type AiAgentResponse = AIAgentResponse

func NewAgentsClient(client *Client) *AgentsClient {
	return &AgentsClient{
		client:  client,
		chatURL: agentsPath,
	}
}

func NewAgentsClientWithHTTPClient(httpClient *http.Client, apiKey string, chatURL string) *AgentsClient {
	agents := NewAgentsClient(NewClient(httpClient, apiKey))
	if strings.TrimSpace(chatURL) != "" {
		agents.chatURL = chatURL
	}

	return agents
}

func (c *AgentsClient) WithURL(rawURL string) *AgentsClient {
	clone := *c
	clone.chatURL = rawURL
	return &clone
}

func (c *AgentsClient) Chat(ctx context.Context, request AIAgentRequest) (*AIAgentResponse, error) {
	if strings.TrimSpace(request.Prompt) == "" {
		return nil, errors.New("sendto: prompt is required")
	}

	var response AIAgentResponse
	if err := c.client.doJSON(ctx, http.MethodPost, c.chatURL, request, &response); err != nil {
		return nil, fmt.Errorf("sendto: chat with AI agent: %w", err)
	}

	return &response, nil
}
