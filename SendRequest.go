package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func parseAndSendData(userPrompt string) (string, error) {
	/*
		This method is involved in parsing the data if needed however nothing seems obvious so far so
	*/
	if userPrompt == "" {
		return "", errors.New("Dont waste my time... please put an input in")
	}
	data := sendToLocalModel{
		Model:  "qwen2.5:1.5b-instruct",
		Prompt: userPrompt,
		System: classifierPrompt,
		Stream: false,
		Options: Options{
			Temperature: 0,
			NumPredict:  20,
		},
		Format: schema,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", errors.New("issue in parsing the data into JSON")
	}
	resp, err := http.Post(
		"http://localhost:11434/api/generate",
		"application/json",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return "", errors.New("issue in recieving the data")
	}
	defer resp.Body.Close()
	responseData, err := io.ReadAll(resp.Body)
	fmt.Println(string(responseData))
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	var percievedHardness OllamaResult
	if err := json.Unmarshal(responseData, &percievedHardness); err != nil {
		return "", fmt.Errorf("issue in parsing received data: %w", err)
	}
	return percievedHardness.Result, nil
}
