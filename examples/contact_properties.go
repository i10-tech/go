package examples

import (
	"context"
	"fmt"
	"os"

	"github.com/i10-tech/go"
)

func contactPropertiesExample() {

	ctx := context.TODO()
	apiKey := os.Getenv("I10_API_KEY")

	client := i10.NewClient(apiKey)

	// Create Contact Property with number type
	createParams := &i10.CreateContactPropertyRequest{
		Key:           "age",
		Type:          "number",
		FallbackValue: 0,
	}

	property, err := client.ContactProperties.CreateWithContext(ctx, createParams)
	if err != nil {
		panic(err)
	}
	fmt.Println("Created contact property with ID: " + property.Id)

	// Create another property with string type
	createStringProperty := &i10.CreateContactPropertyRequest{
		Key:           "country",
		Type:          "string",
		FallbackValue: "US",
	}

	stringProperty, err := client.ContactProperties.CreateWithContext(ctx, createStringProperty)
	if err != nil {
		panic(err)
	}
	fmt.Println("Created contact property with ID: " + stringProperty.Id)

	// Get by ID
	retrievedProperty, err := client.ContactProperties.GetWithContext(ctx, property.Id)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nRetrieved contact property by ID: %v\n", retrievedProperty)

	// List all contact properties
	properties, err := client.ContactProperties.ListWithContext(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nYou have %d contact properties\n", len(properties.Data))
	for _, p := range properties.Data {
		fmt.Printf("Property: %s (type: %s, fallback: %v)\n", p.Key, p.Type, p.FallbackValue)
	}

	// Update contact property
	updateParams := &i10.UpdateContactPropertyRequest{
		Id:            property.Id,
		FallbackValue: 25,
	}

	updated, err := client.ContactProperties.UpdateWithContext(ctx, updateParams)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nUpdated contact property: %s\n", updated.Id)

	// Remove contact property
	removed, err := client.ContactProperties.RemoveWithContext(ctx, property.Id)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Deleted contact property: %s (deleted: %v)\n", removed.Id, removed.Deleted)
}
