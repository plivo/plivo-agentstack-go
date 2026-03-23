// SMS & MMS Examples -- Text and Media Messages
//
// Demonstrates sending SMS (text only) and MMS (with media attachments)
// using the Plivo Agent SDK.
//
// Usage:
//
//	go run ./examples/send_sms [sms|mms|mms-multi]
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/messaging"
)

const (
	src = "+14155551234" // your Plivo number
	dst = "+14155559876" // recipient
)

var client = plivoagent.NewClient("", "")

// SMS: plain text
func sendSMS() {
	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:  src,
		Dst:  dst,
		Text: "Hello from the Plivo Agent SDK!",
	})
	if err != nil {
		log.Fatalf("Failed to send SMS: %v", err)
	}
	fmt.Printf("SMS sent: %v\n", resp.MessageUUID)
}

// MMS: single image
func sendMMS() {
	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:       src,
		Dst:       dst,
		Text:      "Check out this image!",
		Type:      "mms",
		MediaURLs: []string{"https://media.plivo.com/demo/image-sample.jpg"},
	})
	if err != nil {
		log.Fatalf("Failed to send MMS: %v", err)
	}
	fmt.Printf("MMS sent: %v\n", resp.MessageUUID)
}

// MMS: multiple media (image + PDF)
func sendMMSMulti() {
	resp, err := client.Messages.Create(messaging.CreateParams{
		Src:  src,
		Dst:  dst,
		Text: "Here are your documents.",
		Type: "mms",
		MediaURLs: []string{
			"https://media.plivo.com/demo/image-sample.jpg",
			"https://media.plivo.com/demo/invoice.pdf",
		},
	})
	if err != nil {
		log.Fatalf("Failed to send MMS: %v", err)
	}
	fmt.Printf("MMS (multi) sent: %v\n", resp.MessageUUID)
}

func main() {
	choice := "sms"
	if len(os.Args) > 1 {
		choice = os.Args[1]
	}

	switch choice {
	case "sms":
		sendSMS()
	case "mms":
		sendMMS()
	case "mms-multi":
		sendMMSMulti()
	default:
		fmt.Println("Usage: go run ./examples/send_sms [sms | mms | mms-multi]")
		os.Exit(1)
	}
}
