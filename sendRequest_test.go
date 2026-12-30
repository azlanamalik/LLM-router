package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"testing"
)

func TestSendRequestWorking(t *testing.T) {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()
	classification, err := parseAndSendData(
		"hello world myt name is azlan what is yours.",
		ctx,
	)
	if err != nil {
		t.Fatalf("issues in parsing the data error : %s ", err)
	}
	fmt.Println(classification.Answer)
}
