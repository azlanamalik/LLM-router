package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func run(ctx context.Context, client *http.Client) error {
	body := httpTestsend{
		Name:       "azi",
		SecondName: "maly",
		Age:        21,
	}
	jsonparsed, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("Issue in parsing the body : %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://httpbin.org/response-headers",
		bytes.NewReader(jsonparsed),
	)
	if err != nil {
		return fmt.Errorf("Issue with getting a response : %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}
	respRead, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("issue in parsing the value %w", err)
	}
	fmt.Println(string(respRead))
	fmt.Println(resp.ContentLength)
	fmt.Println(resp.Status)
	fmt.Println(resp.StatusCode)
	fmt.Println(resp.Trailer)
	fmt.Println(resp.Cookies())
	for key, value := range resp.Header {
		fmt.Printf("key : %v , value : %v \n", key, value)
	}
	var respUnMarshal httpTestresp
	err = json.Unmarshal(respRead, &respUnMarshal)
	if err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	fmt.Printf("you have correctly formatted the data \n Content length : %v \n Content Type : %v  ", respUnMarshal.ContentLength, respUnMarshal.ContentType)

	return nil
}

func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()
	if err := run(ctx, client); err != nil {
		slog.Error("error with the message of : ", "error", err)
	}
}
