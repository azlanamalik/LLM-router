package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

func parseAndSendData(userPrompt string, ctx context.Context) (classification, error) {
	/*
		This method is involved in parsing the data if needed however nothing seems obvious so far so
	*/
	if userPrompt == "" {
		return classification{}, errors.New("Dont waste my time... please put an input in")
	}
	data := sendToLocalModel{
		Model:  "qwen2.5:1.5b-instruct",
		Prompt: userPrompt,
		System: classifierPrompt,
		Stream: false,
		Options: Options{
			Temperature: 0,
			NumPredict:  128,
		},
		Format: schema,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return classification{}, errors.New("issue in parsing the data into JSON")
	}
	/*
		resp, err := http.Post(
			"http://localhost:11434/api/generate",
			"application/json",
			bytes.NewReader(jsonData),
		)
	*/
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"http://localhost:11434/api/generate",
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(
		req,
	)
	if err != nil {
		return classification{}, errors.New("issue in recieving the data")
	}
	defer resp.Body.Close()
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return classification{}, fmt.Errorf("failed to read response: %w", err)
	}
	var result OllamaResult
	if err := json.Unmarshal(responseData, &result); err != nil {
		return classification{}, fmt.Errorf("decode Ollama response: %w", err)
	}

	var classified classification
	if err := json.Unmarshal([]byte(result.Result), &classified); err != nil {
		return classification{}, fmt.Errorf("decode classification: %w", err)
	}
	return classified, nil
}
