package gemini

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func Test(t *testing.T) {
	err := godotenv.Load("../.env")
	if err != nil {
		t.Fatal("issue in getting the .env file please check if it is created")
	}
	httpClient := &http.Client{
		Timeout: 100 * time.Second,
	}
	newClient, err := NewClient(
		`gemini-3.5-flash-lite`,
		httpClient,
		os.Getenv("GeminiKey"),
	)
	if err != nil {
		fmt.Println(err)
	}
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()
	returnFromModel, err := newClient.Generate(ctx)
	if err != nil {
		t.Fatalf("create Gemini client: %v", err)
	}
	fmt.Println(returnFromModel)
}
