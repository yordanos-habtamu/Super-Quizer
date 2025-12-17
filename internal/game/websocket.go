package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Message types
const (
	MsgTypeJoinQueue     = "join_queue"
	MsgTypeLeaveQueue    = "leave_queue"
	MsgTypeAnswer        = "answer"
	MsgTypeLeaveMatch    = "leave_match"
	MsgTypeMatchFound    = "match_found"
	MsgTypeQuestion      = "question"
	MsgTypeTimerUpdate   = "timer_update"
	MsgTypeAnswerResult  = "answer_result"
	MsgTypeMatchComplete = "match_complete"
	MsgTypeError         = "error"
)

// Client represents a connected WebSocket client
type Client struct {
	ID     int
	Conn   *websocket.Conn
	Send   chan []byte
	Hub    *Hub
	UserID int
	RoomID string
}

// Message represents a WebSocket message
type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// Hub maintains active clients and broadcasts messages
type Hub struct {
	Clients            map[int]*Client
	Register           chan *Client
	Unregister         chan *Client
	Broadcast          chan []byte
	MatchmakingService *MatchmakingService // For cleanup on disconnect
	mu                 sync.RWMutex
}

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[int]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte, 256),
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client.UserID] = client
			h.mu.Unlock()
			log.Printf("Client connected: UserID=%d", client.UserID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.UserID]; ok {
				delete(h.Clients, client.UserID)
				close(client.Send)
				log.Printf("Client disconnected: UserID=%d", client.UserID)

				// Cleanup: Remove from all queues
				if h.MatchmakingService != nil {
					// Remove from all possible quiz queues (1-100)
					// In production, track which queue the user is in
					go func(userID int) {
						ctx := context.Background()
						for quizID := 1; quizID <= 100; quizID++ {
							queueKey := fmt.Sprintf("queue:%d", quizID)
							entries, _ := h.MatchmakingService.Redis.LRange(ctx, queueKey, 0, -1).Result()
							for _, entryJSON := range entries {
								var entry QueueEntry
								if json.Unmarshal([]byte(entryJSON), &entry) == nil && entry.UserID == userID {
									h.MatchmakingService.Redis.LRem(ctx, queueKey, 1, entryJSON)
									log.Printf("Removed disconnected user %d from queue %d", userID, quizID)
								}
							}
						}
					}(client.UserID)
				}
			}
			h.mu.Unlock()

		case message := <-h.Broadcast:
			h.mu.RLock()
			for _, client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.Clients, client.UserID)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// GetClient retrieves a client by user ID
func (h *Hub) GetClient(userID int) (*Client, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.Clients[userID]
	return client, ok
}

// SendToClient sends a message to a specific client
func (h *Hub) SendToClient(userID int, message []byte) {
	h.mu.RLock()
	client, ok := h.Clients[userID]
	h.mu.RUnlock()

	if ok {
		select {
		case client.Send <- message:
		default:
			log.Printf("Failed to send message to client %d", userID)
		}
	}
}

// SendToRoom sends a message to all clients in a room
func (h *Hub) SendToRoom(roomID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.Clients {
		if client.RoomID == roomID {
			select {
			case client.Send <- message:
			default:
				log.Printf("Failed to send message to client in room %s", roomID)
			}
		}
	}
}

// ReadPump pumps messages from the websocket connection to the hub
func (c *Client) ReadPump(handler func(*Client, Message)) {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, messageBytes, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("Invalid message format: %v", err)
			continue
		}

		handler(c, msg)
	}
}

// WritePump pumps messages from the hub to the websocket connection
func (c *Client) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for message := range c.Send {
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Write error: %v", err)
			break
		}
	}
}

// SendMessage sends a typed message to the client
func (c *Client) SendMessage(msgType string, data interface{}) error {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	msg := Message{
		Type: msgType,
		Data: dataBytes,
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	select {
	case c.Send <- msgBytes:
		return nil
	default:
		return nil
	}
}

// SendError sends an error message to the client
func (c *Client) SendError(errorMsg string) {
	c.SendMessage(MsgTypeError, map[string]string{"error": errorMsg})
}
