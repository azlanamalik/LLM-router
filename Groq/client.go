package groq

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	endPoint string = "https://api.groq.com/openai/v1/chat/completions"
)

type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewClient(
	apiKey string,
	model string,
	httpClient *http.Client,
) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("Issue with the API key")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("Issue with selecting the model")
	}
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	return &Client{
		apiKey:     apiKey,
		model:      model,
		httpClient: httpClient,
	}, nil
}
func (c *Client) Generate(
	ctx context.Context,
	prompt string,
) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return "", errors.New("Issue in the prompt")
	}
	payload := completionRequest{
		Model: c.model,
		Messages: []message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}
	//marshal the json so can send http request
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("groq: encode request: %w", err)
	} //converted to json and now have to send with ctx so we can cancels
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endPoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("groq: create request : %w", err)
	}
	req.Header.Set(
		"Authorization",
		"Bearer "+c.apiKey,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf(
			"groq: execute request: %w", err,
		)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		details, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return "", fmt.Errorf("groq: HTTP %d: read error response: %w", resp.StatusCode, err)
		}
		return "", fmt.Errorf("groq: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(details)))
	}
	var result completionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf(
			"groq: decode response: %w", err,
		)
	}

	if len(result.Choices) == 0 {
		return "", errors.New("groq: no completion choices")
	}

	return result.Choices[0].Message.Content, nil

} //context belongs to the induvidual request

//server holds 1 client each time and then each uesr hold their own context so they can cancel
