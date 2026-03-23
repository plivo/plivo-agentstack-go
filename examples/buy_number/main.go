// Search for available phone numbers and buy one.
//
// Usage:
//
//	go run ./examples/buy_number
package main

import (
	"fmt"
	"log"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/phonenumber"
)

func main() {
	client := plivoagent.NewClient("", "")

	// Search for available US local numbers
	results, err := client.PhoneNumbers.Search(phonenumber.SearchParams{
		CountryISO: "US",
		Type:       "local",
		Limit:      5,
	})
	if err != nil {
		log.Fatalf("Search failed: %v", err)
	}

	if len(results.Objects) == 0 {
		fmt.Println("No numbers available.")
		return
	}

	fmt.Println("Available numbers:")
	for _, num := range results.Objects {
		fmt.Printf("  %s  (%s)\n", num.Number, num.Region)
	}

	// Buy the first available number
	first := results.Objects[0].Number
	fmt.Printf("\nBuying %s...\n", first)

	purchase, err := client.PhoneNumbers.Buy(first, nil)
	if err != nil {
		log.Fatalf("Buy failed: %v", err)
	}
	fmt.Printf("Purchased: %s (status: %s)\n", purchase.Message, purchase.Status)
}
