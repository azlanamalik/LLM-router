package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	ENDPOINT string = "https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent"
)

type Client struct {
	model      string
	geminiKey  string
	httpClient *http.Client
	endPoint   string
}

func NewClient(
	model string,
	httpClient *http.Client,
	geminiKey string,
) (Client, error) {
	if strings.TrimSpace(model) == "" {
		return Client{}, fmt.Errorf("model must not be empty")
	}

	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	endpoint := fmt.Sprintf(ENDPOINT, model)
	return Client{
		model:      model,
		httpClient: httpClient,
		geminiKey:  geminiKey,
		endPoint:   endpoint,
	}, nil
}
func (c *Client) Generate(ctx context.Context) (string, error) {
	temperature := float32(0.7)
	maxTokens := uint(2048)
	topP := float32(0.95)

	fakeRequest := Request{
		Contents: []message{
			{
				Role: "user",
				Parts: []text{
					{
						TextContent: "Explain how garbage collection works in Go.",
					},
				},
			},
		},
		GenerationConfig: generationConfig{
			Temperature:    &temperature,
			MaxOutPutToken: &maxTokens,
			TopP:           &topP,
		},
	}
	requestMarshal, err := json.Marshal(fakeRequest)
	if err != nil {
		return "", fmt.Errorf("issue in creating the json : %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endPoint,
		bytes.NewReader(requestMarshal),
	)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("x-goog-api-key", c.geminiKey)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error in sending the http client %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("issue in reading the bytes : %w", err)
	}
	var result Response
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("issue in parsing the variable back to the desired struct : %w", err)
	}
	promptOut := result.Candidates[0].Content.Parts[0].Text
	fmt.Println(promptOut)
	return promptOut, nil
}
