package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type AIService struct {
	endpoint  string
	accessKey string
	client    *http.Client
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionRequest struct {
	Messages              []ChatMessage `json:"messages"`
	Stream                bool          `json:"stream"`
	IncludeFunctionsInfo  bool          `json:"include_functions_info"`
	IncludeRetrievalInfo  bool          `json:"include_retrieval_info"`
	IncludeGuardrailsInfo bool          `json:"include_guardrails_info"`
	MaxTokens             int           `json:"max_tokens,omitempty"`
}

type ChatChoice struct {
	Message ChatMessage `json:"message"`
}

type ChatCompletionResponse struct {
	Choices   []ChatChoice `json:"choices"`
	Retrieval interface{}  `json:"retrieval,omitempty"`
}

func NewAIService() (*AIService, error) {
	endpoint := os.Getenv("DO_AI_AGENT_ENDPOINT")
	if endpoint == "" {
		return nil, fmt.Errorf("DO_AI_AGENT_ENDPOINT environment variable is required")
	}

	accessKey := os.Getenv("DO_AI_AGENT_ACCESS_KEY")
	if accessKey == "" {
		return nil, fmt.Errorf("DO_AI_AGENT_ACCESS_KEY environment variable is required")
	}

	client := &http.Client{
		Timeout: time.Duration(getEnvIntOrDefault("DO_AI_REQUEST_TIMEOUT_SECONDS", 30)) * time.Second,
	}

	return &AIService{
		endpoint:  endpoint,
		accessKey: accessKey,
		client:    client,
	}, nil
}

func (s *AIService) SummarizeContent(ctx context.Context, content string) (string, error) {
	// Create the summarization prompt
	prompt := fmt.Sprintf(`Please provide a concise and informative summary of the following blog post content. 
Focus on the main points, key insights, and important takeaways. Keep the summary between 2-4 sentences.

Content:
%s

Summary:`, content)

	request := ChatCompletionRequest{
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream:                false,
		IncludeFunctionsInfo:  false,
		IncludeRetrievalInfo:  false,
		IncludeGuardrailsInfo: false,
		MaxTokens:             getEnvIntOrDefault("DO_AI_MAX_TOKENS", 2000),
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	url := s.endpoint + "/api/v1/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.accessKey)

	// Send request
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("AI service returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var response ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from AI service")
	}

	summary := response.Choices[0].Message.Content
	if summary == "" {
		return "", fmt.Errorf("empty summary returned from AI service")
	}

	return summary, nil
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := fmt.Sscanf(valueStr, "%d", new(int)); err == nil && value == 1 {
			var result int
			fmt.Sscanf(valueStr, "%d", &result)
			return result
		}
	}
	return defaultValue
}
