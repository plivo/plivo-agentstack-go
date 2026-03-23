# CLAUDE.md — plivo-agentstack-go

## Project overview

Go SDK for the Plivo Voice AI Agent platform. Idiomatic sub-package structure with `internal/transport` for shared HTTP logic. Covers REST client (Agent CRUD, Call management, Number assignment, Session history) and WebSocket server (VoiceApp with typed event routing).

## Repository layout

```
plivo-agentstack-go/
  go.mod
  client.go              # Client struct, NewClient(), sub-service wiring
  errors.go              # Type aliases re-exporting from internal/transport
  types.go               # Meta, ListParams, shared response types
  internal/
    transport/
      http.go            # Transport — auth, retry (429 + 5xx), error mapping
                         # Also defines PlivoError, NotFoundError, AuthError, etc.
      http_test.go       # Transport tests
  agent/
    agent.go             # Service — Create/Get/List/Update/Delete
    agent_test.go        # Agent service tests
  call/
    call.go              # Service — Initiate/Connect/Dial
    call_test.go         # Call service tests
  number/
    number.go            # Service — Assign/List/Unassign
    number_test.go       # Number service tests
  session/
    session.go           # Service — List/Get
    session_test.go      # Session service tests
  voice/
    app.go               # App — WS server, event routing, handler registration
    session.go           # Session — per-connection handle (SendToolResult, SendText, etc.)
    events.go            # 25 typed event structs + Event interface + ParseEvent()
    app_test.go          # VoiceApp WS tests
    events_test.go       # Event parsing tests
    session_test.go      # Session message tests
  webhook/
    webhook.go           # ValidateSignatureV3() for v3 webhook verification
    webhook_test.go      # Webhook tests
  examples/
    basic_agent/main.go  # Minimal agent example
    outbound_call/main.go # Outbound call example
```

## Build & test

```bash
go build ./...
go test ./... -v    # ~69 tests
go vet ./...
```

## Code conventions

- Sub-package architecture: `agent/`, `call/`, `number/`, `session/`, `voice/`, `webhook/`
- Shared HTTP transport in `internal/transport/` (module-private)
- Error types defined in `internal/transport`, re-exported via type aliases in root package
- Exported types use PascalCase, private fields use camelCase
- JSON tags use snake_case to match API
- url tags use snake_case for query params (via go-querystring)
- Error types embed PlivoError, use errors.As() for type checking
- Services use pointer receivers, return (result, error)
- VoiceApp handlers are goroutine-safe, panics are recovered

## Dependencies

- `gorilla/websocket` — WebSocket upgrade and handling
- `google/go-querystring` — query param encoding
- stdlib only for HTTP, testing, JSON
