// MCP Server Integration -- Voice Agent with External Tool Servers
//
// Config: stt + llm + tts + mcp_servers
//
// Demonstrates connecting MCP (Model Context Protocol) servers to a voice
// agent. MCP servers provide tools that the LLM can call -- hosted externally.
//
// Two MCP server types:
//   - HTTP: Connect to an MCP server over HTTP (SSE or streamable HTTP)
//   - Stdio: Spawn an MCP server as a subprocess
//
// MCP tools are discovered automatically at session start. Tool calls
// are handled server-side -- results go directly to the LLM without
// hitting the customer WebSocket.
//
// Run:
//
//	go run examples/pipeline_mcp/main.go
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/voice"
)

var (
	deepgramAPIKey  = os.Getenv("DEEPGRAM_API_KEY")
	openaiAPIKey    = os.Getenv("OPENAI_API_KEY")
	elevenLabsKey   = os.Getenv("ELEVENLABS_API_KEY")
	mcpServerURL    = os.Getenv("MCP_SERVER_URL")
)

var client = plivoagent.NewClient("", "")

var lookupAccountTool = map[string]interface{}{
	"name":        "lookup_account",
	"description": "Look up a customer account by phone number",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"phone": map[string]interface{}{"type": "string", "description": "Customer phone number"},
		},
		"required": []string{"phone"},
	},
}

func initAgent() {
	if mcpServerURL == "" {
		mcpServerURL = "http://localhost:3001/mcp"
	}

	a, err := client.Agents.Create(agent.CreateParams{
		AgentName: "MCP-Enabled Agent",
		STT: map[string]interface{}{
			"provider": "deepgram",
			"model":    "nova-3",
			"language": "en",
			"api_key":  deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"temperature":   0.2,
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a helpful support agent. You have access to tools from both the platform and external MCP servers. Use them as needed to help customers.",
			"tools":         []interface{}{lookupAccountTool},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs",
			"voice":    "EXAVITQu4vr4xnSDxMaL",
			"model":    "eleven_flash_v2_5",
			"api_key":  elevenLabsKey,
		},

		// --- MCP Servers ---
		// Tools from these servers are added to the LLM automatically.
		// MCP tool calls are handled server-side (not routed to customer WS).
		McpServers: []interface{}{
			// HTTP MCP server -- connect to a running server
			map[string]interface{}{
				"type": "http",
				"url":  mcpServerURL,
				// Optional: filter which tools to expose
				// "allowed_tools": []string{"search_docs", "create_ticket"},
				// Optional: auth headers
				// "headers": map[string]interface{}{"Authorization": "Bearer sk-..."},
			},

			// Stdio MCP server -- spawned as a subprocess
			// Uncomment to use a local SQLite MCP server:
			// map[string]interface{}{
			//     "type":    "stdio",
			//     "command": "npx",
			//     "args":    []string{"-y", "@modelcontextprotocol/server-sqlite", "/tmp/test.db"},
			// },
		},

		WelcomeGreeting: "Hello! I'm your support agent with extended tool access. How can I help?",
		WebsocketURL:    "ws://localhost:9000/ws",
		SpeaksFirst:     "agent",
		SemanticVAD: map[string]interface{}{
			"completed_turn_delay_ms":  250,
			"incomplete_turn_delay_ms": 1200,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	fmt.Printf("Agent created: %s\n", a.AgentUUID)
}

func main() {
	initAgent()

	app := voice.NewApp()

	app.OnSetup(func(s *voice.Session, e *voice.AgentSessionStarted) {
		fmt.Printf("Session started: %s\n", s.AgentSessionID)
		s.Update(map[string]interface{}{
			"events": map[string]interface{}{"metrics_events": true},
		})
	})

	// Handle regular tool calls (non-MCP).
	// MCP tool calls are handled server-side and never reach this handler.
	app.OnToolCall(func(s *voice.Session, e *voice.ToolCall) {
		fmt.Printf("  Tool call: %s(%v)\n", e.Name, e.Arguments)

		switch e.Name {
		case "lookup_account":
			s.SendToolResult(e.ID, map[string]interface{}{
				"name":       "Jane Smith",
				"account_id": "ACC-12345",
				"status":     "active",
			})
		default:
			s.SendToolError(e.ID, "Unknown tool: "+e.Name)
		}
	})

	app.On("turn.metrics", func(s *voice.Session, e voice.Event) {
		m := e.(*voice.TurnMetrics)
		fmt.Printf("  Metrics [turn %d]: perceived=%dms llm_ttft=%dms\n",
			m.TurnNumber, m.UserPerceivedMs, m.LLMTtftMs)
	})

	app.OnTurnCompleted(func(s *voice.Session, e *voice.TurnCompleted) {
		fmt.Printf("  User:  %s\n", e.UserText)
		fmt.Printf("  Agent: %s\n", e.AgentText)
	})

	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		intr := e.(*voice.Interruption)
		fmt.Printf("  Interrupted: '%s'\n", intr.InterruptedText)
	})

	app.OnSessionEnded(func(s *voice.Session, e *voice.AgentSessionEnded) {
		fmt.Printf("Session ended: %ds, %d turns\n", e.DurationSeconds, e.TurnCount)
	})

	log.Fatal(app.Run(":9000"))
}
