// WhatsApp Examples -- All Message Types
//
// Demonstrates every WhatsApp message type supported by the SDK:
// text, media, template, interactive buttons, list, CTA URL, and location.
//
// Usage:
//
//	go run ./examples/whatsapp [text|media|template|buttons|list|cta|location]
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/messaging"
)

const (
	src = "+14155551234" // your WhatsApp Business number
	dst = "+14155559876" // recipient
)

var client = plivoagent.NewClient("", "")

// Text message
func sendText() {
	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:  src,
		Dst:  dst,
		Type: "whatsapp",
		Text: "Hello from the Plivo Agent SDK!",
	})
	if err != nil {
		log.Fatalf("Failed to send text: %v", err)
	}
	fmt.Printf("Text sent: %v\n", resp.MessageUUID)
}

// Media message (image with caption)
func sendMedia() {
	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:       src,
		Dst:       dst,
		Type:      "whatsapp",
		Text:      "Here is your receipt.",
		MediaURLs: []string{"https://media.plivo.com/demo/image-sample.jpg"},
	})
	if err != nil {
		log.Fatalf("Failed to send media: %v", err)
	}
	fmt.Printf("Media sent: %v\n", resp.MessageUUID)
}

// Template message (with body params, currency, datetime, button)
func sendTemplate() {
	tpl := messaging.NewTemplate("order_confirmation", "en").
		AddHeaderMedia("https://media.plivo.com/demo/banner.jpg").
		AddBodyParam("Alice").
		AddBodyParam("ORD-42").
		AddBodyCurrency("$12.99", "USD", 12990).
		AddBodyDatetime("2026-03-07T10:30:00Z").
		AddButtonParam("url", 0, "https://example.com/track/ORD-42").
		Build()

	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:      src,
		Dst:      dst,
		Type:     "whatsapp",
		Template: tpl,
	})
	if err != nil {
		log.Fatalf("Failed to send template: %v", err)
	}
	fmt.Printf("Template sent: %v\n", resp.MessageUUID)
}

// Interactive: quick reply buttons
func sendButtons() {
	interactive := messaging.InteractiveButton(
		"How would you rate your experience?",
		[]map[string]string{
			{"id": "great", "title": "Great"},
			{"id": "okay", "title": "Okay"},
			{"id": "poor", "title": "Poor"},
		},
		map[string]interface{}{"type": "text", "text": "Feedback"},
		"Powered by Plivo",
	)

	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:         src,
		Dst:         dst,
		Type:        "whatsapp",
		Interactive: interactive,
	})
	if err != nil {
		log.Fatalf("Failed to send buttons: %v", err)
	}
	fmt.Printf("Buttons sent: %v\n", resp.MessageUUID)
}

// Interactive: list message
func sendList() {
	interactive := messaging.InteractiveList(
		"Browse our menu and pick your favorite.",
		"View Menu",
		[]map[string]interface{}{
			{
				"title": "Pizza",
				"rows": []map[string]interface{}{
					{"id": "margherita", "title": "Margherita", "description": "$10"},
					{"id": "pepperoni", "title": "Pepperoni", "description": "$12"},
				},
			},
			{
				"title": "Sides",
				"rows": []map[string]interface{}{
					{"id": "fries", "title": "Fries", "description": "$4"},
					{"id": "salad", "title": "Garden Salad", "description": "$6"},
				},
			},
		},
		"Mario's Pizza",
		"Prices include tax",
	)

	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:         src,
		Dst:         dst,
		Type:        "whatsapp",
		Interactive: interactive,
	})
	if err != nil {
		log.Fatalf("Failed to send list: %v", err)
	}
	fmt.Printf("List sent: %v\n", resp.MessageUUID)
}

// Interactive: CTA URL
func sendCTA() {
	interactive := messaging.InteractiveCtaURL(
		"Track your order in real time.",
		"Track Order",
		"https://example.com/track/ORD-42",
		nil,
		"Powered by Plivo",
	)

	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:         src,
		Dst:         dst,
		Type:        "whatsapp",
		Interactive: interactive,
	})
	if err != nil {
		log.Fatalf("Failed to send CTA: %v", err)
	}
	fmt.Printf("CTA sent: %v\n", resp.MessageUUID)
}

// Location message
func sendLocation() {
	location := messaging.BuildLocation(37.7749, -122.4194, "Plivo HQ", "201 Spear St, San Francisco, CA 94105")

	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:      src,
		Dst:      dst,
		Type:     "whatsapp",
		Location: location,
	})
	if err != nil {
		log.Fatalf("Failed to send location: %v", err)
	}
	fmt.Printf("Location sent: %v\n", resp.MessageUUID)
}

func main() {
	choice := "text"
	if len(os.Args) > 1 {
		choice = os.Args[1]
	}

	switch choice {
	case "text":
		sendText()
	case "media":
		sendMedia()
	case "template":
		sendTemplate()
	case "buttons":
		sendButtons()
	case "list":
		sendList()
	case "cta":
		sendCTA()
	case "location":
		sendLocation()
	default:
		fmt.Println("Usage: go run ./examples/whatsapp [text | media | template | buttons | list | cta | location]")
		os.Exit(1)
	}
}
