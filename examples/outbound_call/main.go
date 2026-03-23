package main

import (
	"fmt"
	"log"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/call"
	"github.com/plivo/plivo-agentstack-go/session"
)

func main() {
	// Create a REST client
	client := plivoagent.NewClient("YOUR_AUTH_ID", "YOUR_AUTH_TOKEN")

	// Create an agent
	a, err := client.Agents.Create(agent.CreateParams{
		AgentName:    "Outbound Sales Agent",
		WebsocketURL: "wss://your-server.com/ws",
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	fmt.Printf("Created agent: %s\n", a.AgentUUID)

	// Initiate an outbound call
	c, err := client.Calls.Initiate(call.InitiateParams{
		AgentID: a.AgentUUID,
		From:    "+14155551234",
		To:      []string{"+19876543210"},
	})
	if err != nil {
		log.Fatalf("Failed to initiate call: %v", err)
	}
	fmt.Printf("Call initiated: %s (status: %s)\n", c.CallUUID, c.Status)

	// Assign a phone number to the agent
	num, err := client.Numbers.Assign(a.AgentUUID, "+14155551234")
	if err != nil {
		log.Fatalf("Failed to assign number: %v", err)
	}
	fmt.Printf("Number assigned: %s\n", num.Number)

	// List sessions
	sessions, err := client.Sessions.List(session.ListParams{
		Limit:   10,
		AgentID: a.AgentUUID,
	})
	if err != nil {
		log.Fatalf("Failed to list sessions: %v", err)
	}
	fmt.Printf("Sessions: %d total\n", sessions.Meta.TotalCount)
}
