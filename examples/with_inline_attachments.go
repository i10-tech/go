package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func inlineAttachmentExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("I10_API_KEY")

	if apiKey == "" {
		panic("Api Key is missing")
	}

	client := i10.NewClient(apiKey)

	// Create attachments objects
	attachment := &i10.Attachment{
		Path:      "https://example.com/static/brand/logo.png",
		Filename:  "logo.png",
		ContentId: "my-test-image",
	}

	params := &i10.SendEmailRequest{
		To:          []string{"delivered@example.com"},
		From:        "onboarding@example.com",
		Text:        "email with inline content attachment",
		Html:        "<p>This is an email with an <img width=100 height=40 src=\"cid:my-test-image\" /> embed image</p>",
		Subject:     "Email with inline attachment",
		Attachments: []*i10.Attachment{attachment},
	}

	sent, err := client.Emails.SendWithContext(ctx, params)
	if err != nil {
		panic(err)
	}
	fmt.Println(sent.Id)
}
