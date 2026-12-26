package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func suppressionsExample() {
	ctx := context.TODO()
	apiKey := os.Getenv("I10_API_KEY")

	client := i10.NewClient(apiKey)

	// Add a single email address to the suppression list.
	suppression, err := client.Suppressions.AddWithContext(ctx, &i10.AddSuppressionRequest{
		Email: "steve.wozniak@gmail.com",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Created suppression id: " + suppression.Id)

	// List suppressions, optionally filtered by origin.
	limit := 20
	list, err := client.Suppressions.ListWithContext(ctx, &i10.ListSuppressionsOptions{
		Origin: i10.SuppressionOriginBounce,
		Limit:  &limit,
	})
	if err != nil {
		panic(err)
	}
	for _, entry := range list.Data {
		sourceId := "none"
		if entry.SourceId != nil {
			sourceId = *entry.SourceId
		}
		fmt.Printf("%s (%s) source: %s\n", entry.Email, entry.Origin, sourceId)
	}
	fmt.Printf("Has more: %v\n", list.HasMore)

	// Get accepts either a suppression ID or an email address.
	retrieved, err := client.Suppressions.GetWithContext(ctx, "steve.wozniak@gmail.com")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Retrieved suppression: %v\n", retrieved)

	// Remove accepts either a suppression ID or an email address.
	removed, err := client.Suppressions.RemoveWithContext(ctx, suppression.Id)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Removed suppression %s: %v\n", removed.Id, removed.Deleted)

	// Add up to 100 suppressions at once.
	batchAdded, err := client.Suppressions.Batch.AddWithContext(ctx, &i10.BatchAddSuppressionsRequest{
		Emails: []string{"steve.wozniak@gmail.com", "steve.jobs@gmail.com"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Batch added %d suppressions\n", len(batchAdded.Data))

	// Remove up to 100 suppressions at once, by email address or by ID.
	batchRemoved, err := client.Suppressions.Batch.RemoveWithContext(ctx, &i10.BatchRemoveSuppressionsRequest{
		Emails: []string{"steve.wozniak@gmail.com", "steve.jobs@gmail.com"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Batch removed %d suppressions\n", len(batchRemoved.Data))
}
