# i10 Go SDK

Go library for the [i10](https://i10.tech) API. Requires Go 1.23 or newer.

Documentation: [https://docs.i10.tech](https://docs.i10.tech)

## Install

```bash
go get github.com/i10-tech/go
```

## Setup

Create an API key in the [i10 Console](https://dash.i10.tech), set `I10_API_KEY` in your environment, and pass it to `i10.NewClient`:

```go
package main

import (
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func main() {
	client := i10.NewClient(os.Getenv("I10_API_KEY"))

	sent, err := client.Emails.Send(&i10.SendEmailRequest{
		From:    "Acme <hello@example.com>",
		To:      []string{"ada@example.com"},
		Subject: "Hello world",
		Html:    "<strong>It works.</strong>",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Email %s sent\n", sent.Id)
}
```

## Usage

Send a batch of emails:

```go
package main

import (
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func main() {
	client := i10.NewClient(os.Getenv("I10_API_KEY"))

	batch, err := client.Batch.Send([]*i10.SendEmailRequest{
		{
			From:    "Acme <hello@example.com>",
			To:      []string{"ada@example.com"},
			Subject: "Hello",
			Html:    "<p>First email</p>",
		},
		{
			From:    "Acme <hello@example.com>",
			To:      []string{"grace@example.com"},
			Subject: "Hello",
			Html:    "<p>Second email</p>",
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Sent %d emails\n", len(batch.Data))
}
```

Verify a webhook signature:

```go
package main

import (
	"io"
	"net/http"
	"os"

	"github.com/i10-tech/go"
)

func main() {
	client := i10.NewClient(os.Getenv("I10_API_KEY"))

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		err = client.Webhooks.Verify(&i10.VerifyWebhookOptions{
			Payload: string(body),
			Headers: i10.WebhookHeaders{
				Id:        r.Header.Get("webhook-id"),
				Timestamp: r.Header.Get("webhook-timestamp"),
				Signature: r.Header.Get("webhook-signature"),
			},
			WebhookSecret: os.Getenv("I10_WEBHOOK_SECRET"),
		})
		if err != nil {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}
```

Handle API errors with `errors.As` and `errors.Is`. HTTP 429 responses return `*i10.RateLimitError`; other non-2xx responses return `*i10.I10Error`:

```go
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func main() {
	client := i10.NewClient(os.Getenv("I10_API_KEY"))

	_, err := client.Emails.Get("email-id")
	if err != nil {
		var rateLimit *i10.RateLimitError
		var apiError *i10.I10Error

		switch {
		case errors.As(err, &rateLimit):
			fmt.Printf("Rate limited: %s (Retry-After: %s)\n",
				rateLimit.Message, rateLimit.RetryAfter)
		case errors.As(err, &apiError):
			fmt.Printf("Status: %d, name: %s, message: %s\n",
				apiError.StatusCode, apiError.Name, apiError.Message)
		default:
			fmt.Printf("Request failed: %v\n", err)
		}

		if errors.Is(err, i10.ErrRateLimit) {
			fmt.Println("Back off before retrying.")
		}
	}
}
```

The SDK does not retry requests automatically. More examples are in the [examples](./examples) directory.

## Configuration

| Environment variable | Usage                   | Default                 |
| -------------------- | ----------------------- | ----------------------- |
| `I10_API_KEY`        | Passed to `i10.NewClient` | (required)            |
| `I10_BASE_URL`       | Overrides default base URL | `https://api.i10.tech/` |

Pass a custom `*http.Client` with `i10.NewCustomClient(httpClient, apiKey)`.

## Feature status

The API does not have every feature yet. These work today: emails, batches, domains, API keys, templates, webhooks, suppressions, logs and usage.

The SDK also has the methods for contacts, segments, topics, broadcasts, automations, events, inboxes, received emails, OAuth grants, security checks, domain claims, connect links and Forge. Until the API supports them, they return an error, usually `not_found`.

## Releasing

Update `version` in `i10.go` and push a semantic version tag (for example `v0.1.0`) on `main`. CI runs tests, publishes a GitHub Release, and indexes the tag on the Go module proxy.

## License

MIT License. See [LICENSE](./LICENSE).
