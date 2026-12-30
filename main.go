package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	groq "llm-router/Groq"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()
	if err := run(ctx); err != nil {
		slog.Error(
			"application failed",
			"error", err,
		)
	}
	os.Exit(1)
}
func run(ctx context.Context) error {
	firstTime := time.Now()
	fmt.Println("starting initialisation")
	go parseAndSendData("warming the model", ctx) // warm up the local model while waiting for input
	//if we send a data we can warm up the model on local memory and measure time to ensure model is working as intended before client use
	reader := bufio.NewReader(os.Stdin)
	prompt, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("issue in reading from OS : ", err)
	}
	result, err := parseAndSendData(prompt, ctx)
	if err != nil {
		log.Fatal("issue in sending data", err)
	}
	fmt.Println("program has been running for: ", time.Since(firstTime))
	switch result.Difficulty {
	case 1:
		fmt.Println("we are staying local")
		fmt.Println(result.Answer)
	case 2:
		fmt.Println("Groq")
	case 3:
		fmt.Println("Gemini")
	case 4:
		fmt.Println("OPENAI High")
	case 5:
		fmt.Println("OPENAI Xtra High")
	}
	return nil
}
func runGroq(ctx context.Context) error {
	err := godotenv.Load()
	if err != nil {
		return errors.New("forgot a .env file....")
	}
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	groqClient, err := groq.NewClient(
		os.Getenv("groqKey"),
		"openai/gpt-oss-20b",
		httpClient,
	)
	if err != nil {
		return fmt.Errorf(
			"initialise Groq client: %w", err,
		)
	}
	ctx, cancel := context.WithTimeout(
		ctx,
		20*time.Second,
	)
	defer cancel()

	start := time.Now()

	response, err := groqClient.Generate(
		ctx,
		"Explain dependency injection in Go",
	)
	if err != nil {
		return err
	}

	slog.Info(
		"completion received",
		"provider", "groq",
		"duration", time.Since(start),
	)

	fmt.Println(response)

	return nil

}
