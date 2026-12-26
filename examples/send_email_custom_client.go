package examples

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/i10-tech/go"
)

func sendEmailCustomClientExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("I10_API_KEY")

	httpClient := &http.Client{
		Timeout: 120 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	// Create i10 client with the custom HTTP client
	client := i10.NewCustomClient(httpClient, apiKey)

	// Send params
	params := &i10.SendEmailRequest{
		To:      []string{"delivered@example.com"},
		From:    "onboarding@example.com",
		Text:    "hello world",
		Subject: "Hello from Golang",
		Cc:      []string{"cc@example.com"},
		Bcc:     []string{"ccc@example.com"},
		ReplyTo: "to@example.com",
	}

	sent, err := client.Emails.SendWithContext(ctx, params)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Sent basic email: %s\n", sent.Id)

	// Sending with IdempotencyKey
	options := &i10.SendEmailOptions{
		IdempotencyKey: "unique-idempotency-key",
	}

	sent, err = client.Emails.SendWithOptions(ctx, params, options)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Sent email with idempotency key: %s\n", sent.Id)

	// Get Email
	email, err := client.Emails.GetWithContext(ctx, sent.Id)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v\n", email)
}
