package voice

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// HandlerFunc is the signature for event handlers.
type HandlerFunc func(session *Session, event Event)

// LifecycleFunc is the signature for connect/disconnect handlers.
type LifecycleFunc func(session *Session)

// ErrorHandlerFunc is the signature for handler error callbacks.
type ErrorHandlerFunc func(session *Session, event Event, err interface{})

// App is a WebSocket server that receives connections and routes events.
type App struct {
	handlers       map[string]HandlerFunc
	catchAll       HandlerFunc
	onConnect      LifecycleFunc
	onDisconnect   LifecycleFunc
	onHandlerError ErrorHandlerFunc
	upgrader       websocket.Upgrader
	mu             sync.RWMutex
}

// NewApp creates a new App.
func NewApp() *App {
	return &App{
		handlers: make(map[string]HandlerFunc),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// On registers a handler for a specific event type.
func (app *App) On(eventType string, handler HandlerFunc) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.handlers[eventType] = handler
}

// OnEvent registers a catch-all handler for every event.
func (app *App) OnEvent(handler HandlerFunc) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.catchAll = handler
}

// OnConnect registers a handler called when a WebSocket connects.
func (app *App) OnConnect(handler LifecycleFunc) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.onConnect = handler
}

// OnDisconnect registers a handler called when a WebSocket disconnects.
func (app *App) OnDisconnect(handler LifecycleFunc) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.onDisconnect = handler
}

// OnHandlerError registers a callback for handler exceptions.
func (app *App) OnHandlerError(handler ErrorHandlerFunc) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.onHandlerError = handler
}

// Typed On* convenience methods

// OnSetup registers a handler for session.started events.
func (app *App) OnSetup(handler func(session *Session, event *AgentSessionStarted)) {
	app.On("session.started", func(s *Session, e Event) {
		if typed, ok := e.(*AgentSessionStarted); ok {
			handler(s, typed)
		}
	})
}

// OnToolCall registers a handler for tool.called events.
func (app *App) OnToolCall(handler func(session *Session, event *ToolCall)) {
	app.On("tool.called", func(s *Session, e Event) {
		if typed, ok := e.(*ToolCall); ok {
			handler(s, typed)
		}
	})
}

// OnTurnCompleted registers a handler for turn.completed events.
func (app *App) OnTurnCompleted(handler func(session *Session, event *TurnCompleted)) {
	app.On("turn.completed", func(s *Session, e Event) {
		if typed, ok := e.(*TurnCompleted); ok {
			handler(s, typed)
		}
	})
}

// OnSessionEnded registers a handler for session.ended events.
func (app *App) OnSessionEnded(handler func(session *Session, event *AgentSessionEnded)) {
	app.On("session.ended", func(s *Session, e Event) {
		if typed, ok := e.(*AgentSessionEnded); ok {
			handler(s, typed)
		}
	})
}

// OnError registers a handler for session.error events.
func (app *App) OnError(handler func(session *Session, event *ErrorEvent)) {
	app.On("session.error", func(s *Session, e Event) {
		if typed, ok := e.(*ErrorEvent); ok {
			handler(s, typed)
		}
	})
}

// ServeHTTP implements http.Handler for use with http.ListenAndServe.
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	app.HandleHTTP(w, r)
}

// HandleHTTP upgrades the HTTP connection to WebSocket and handles events.
func (app *App) HandleHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := app.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("plivo-agent: websocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	session := newSession(conn)
	defer session.close()

	// on_connect
	app.mu.RLock()
	onConnect := app.onConnect
	app.mu.RUnlock()
	if onConnect != nil {
		app.safeCall(func() { onConnect(session) }, session, nil)
	}

	// Read loop
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("plivo-agent: websocket read error for session %s: %v", session.AgentSessionID, err)
			}
			break
		}

		event, parseErr := ParseEvent(message)
		if parseErr != nil {
			log.Printf("plivo-agent: event parse error: %v", parseErr)
			continue
		}

		eventType := event.EventType()

		// Extract raw data for metadata
		var raw map[string]interface{}
		_ = json.Unmarshal(message, &raw)

		// Set session metadata from events
		if eventType == "session.started" {
			if id, ok := raw["agent_session_id"].(string); ok {
				session.AgentSessionID = id
			}
			if id, ok := raw["call_id"].(string); ok {
				session.CallUUID = id
			}
		}
		if eventType == "start" {
			if startData, ok := raw["start"].(map[string]interface{}); ok {
				if streamID, ok := raw["streamId"].(string); ok {
					session.StreamID = streamID
				} else if streamID, ok := startData["streamId"].(string); ok {
					session.StreamID = streamID
				}
				if callID, ok := startData["callId"].(string); ok && session.CallUUID == "" {
					session.CallUUID = callID
				}
			}
		}

		// Dispatch catch-all
		app.mu.RLock()
		catchAll := app.catchAll
		app.mu.RUnlock()
		if catchAll != nil {
			app.safeCall(func() { catchAll(session, event) }, session, event)
		}

		// Dispatch type-specific handler
		app.mu.RLock()
		handler, ok := app.handlers[eventType]
		app.mu.RUnlock()
		if ok {
			app.safeCall(func() { handler(session, event) }, session, event)
		}

		// Break on session end
		if eventType == "session.ended" || eventType == "stop" {
			break
		}
	}

	// on_disconnect
	app.mu.RLock()
	onDisconnect := app.onDisconnect
	app.mu.RUnlock()
	if onDisconnect != nil {
		app.safeCall(func() { onDisconnect(session) }, session, nil)
	}
}

// Run starts the App as a standalone HTTP server.
func (app *App) Run(addr string) error {
	log.Printf("plivo-agent: VoiceApp listening on %s", addr)
	return http.ListenAndServe(addr, app)
}

func (app *App) safeCall(fn func(), session *Session, event Event) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("plivo-agent: handler panic for session %s: %v", session.AgentSessionID, r)
			app.mu.RLock()
			errHandler := app.onHandlerError
			app.mu.RUnlock()
			if errHandler != nil {
				errHandler(session, event, r)
			}
		}
	}()
	fn()
}
