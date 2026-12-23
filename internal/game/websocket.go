package game

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// Message types
const (
	MsgTypeJoinQueue           = "join_queue"
	MsgTypeLeaveQueue          = "leave_queue"
	MsgTypeAnswer              = "answer"
	MsgTypeLeaveMatch          = "leave_match"
	MsgTypeStartSolo           = "start_solo"
	MsgTypeStartBotMatch       = "start_bot_match"
	MsgTypeRejoinMatch         = "rejoin_match"
	MsgTypeMatchFound          = "match_found"
	MsgTypeMatchStateSync      = "match_state_sync"
	MsgTypeBotMatchAvailable   = "bot_match_available"
	MsgTypeQuestion            = "question"
	MsgTypeTimerUpdate         = "timer_update"
	MsgTypeAnswerResult        = "answer_result"
	MsgTypeScoreUpdate         = "score_update"
	MsgTypePlayerDisconnected  = "player_disconnected"
	MsgTypeMatchComplete       = "match_complete"
	MsgTypeAchievementUnlocked = "achievement_unlocked"
	MsgTypeChallengeSend       = "challenge_send"
	MsgTypeChallengeSent       = "challenge_sent"
	MsgTypeChallengeReceived   = "challenge_received"
	MsgTypeChallengeAccept     = "challenge_accept"
	MsgTypeChallengeDecline    = "challenge_decline"
	MsgTypeChallengeDeclined   = "challenge_declined"
	MsgTypeRoomCreate          = "room_create"
	MsgTypeRoomJoin            = "room_join"
	MsgTypeRoomReady           = "room_ready"
	MsgTypeRoomLeave           = "room_leave"
	MsgTypeRoomStart           = "room_start"
	MsgTypeRoomUpdated         = "room_updated"
	MsgTypePresenceUpdate      = "presence_update"
	MsgTypeEmote               = "emote"
	MsgTypeError               = "error"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// Client represents a connected WebSocket client
type Client struct {
	ID     int
	Conn   *websocket.Conn
	Send   chan []byte
	Hub    *Hub
	UserID int
	RoomID string

	mu     sync.Mutex
	closed bool
}

// TrySend safely enqueues a message without panicking if the client channel was already closed.
func (c *Client) TrySend(msg []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	select {
	case c.Send <- msg:
		return true
	default:
		return false
	}
}

// CloseSend closes the outbound channel at most once.
func (c *Client) CloseSend() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.Send)
	}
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
	MatchmakingService *MatchmakingService // For queue cleanup on disconnect
	OnDisconnect       func(userID int, roomID string)
	instanceID         string
	redisPubSub        *redis.Client
	mu                 sync.RWMutex
}

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[int]*Client),
		Register:   make(chan *Client, 64),
		Unregister: make(chan *Client, 64),
		Broadcast:  make(chan []byte, 256),
		instanceID: uuid.NewString(),
	}
}

// Shutdown cleanly closes all connected WebSocket client outbound channels.
func (h *Hub) Shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for uid, client := range h.Clients {
		client.CloseSend()
		delete(h.Clients, uid)
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			if old, exists := h.Clients[client.UserID]; exists && old != client {
				// Preserve active RoomID across reconnects if applicable
				if client.RoomID == "" && old.RoomID != "" {
					client.RoomID = old.RoomID
				}
				old.CloseSend()
			}
			h.Clients[client.UserID] = client
			h.mu.Unlock()
			log.Printf("Client connected: UserID=%d", client.UserID)
			h.broadcastPresence(client.UserID, "online")

		case client := <-h.Unregister:
			var shouldCleanup bool
			var roomID string

			h.mu.Lock()
			if current, ok := h.Clients[client.UserID]; ok && current == client {
				roomID = client.RoomID
				delete(h.Clients, client.UserID)
				client.CloseSend()
				shouldCleanup = true
				log.Printf("Client disconnected: UserID=%d", client.UserID)
			} else {
				// Stale connection replaced by a newer tab/reconnect; close only this old client
				client.CloseSend()
			}
			h.mu.Unlock()

			if shouldCleanup {
				h.broadcastPresence(client.UserID, "offline")
				if h.MatchmakingService != nil {
					go h.MatchmakingService.LeaveAllQueues(client.UserID)
				}
				if h.OnDisconnect != nil {
					go h.OnDisconnect(client.UserID, roomID)
				}
			}

		case message := <-h.Broadcast:
			h.mu.RLock()
			var slow []*Client
			for _, client := range h.Clients {
				if !client.TrySend(message) {
					slow = append(slow, client)
				}
			}
			h.mu.RUnlock()

			if len(slow) > 0 {
				h.mu.Lock()
				for _, client := range slow {
					if current, ok := h.Clients[client.UserID]; ok && current == client {
						delete(h.Clients, client.UserID)
						client.CloseSend()
					}
				}
				h.mu.Unlock()
			}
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

// GetClientRoom safely reads the RoomID for a connected client
func (h *Hub) GetClientRoom(userID int) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if client, ok := h.Clients[userID]; ok {
		return client.RoomID
	}
	return ""
}

// GetUserPresence returns "in_match", "online", or "offline" for userID.
func (h *Hub) GetUserPresence(userID int) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.Clients[userID]
	if !ok {
		return "offline"
	}
	if client.RoomID != "" {
		return "in_match"
	}
	return "online"
}

func (h *Hub) broadcastPresence(userID int, status string) {
	payload, err := json.Marshal(map[string]interface{}{
		"type": MsgTypePresenceUpdate,
		"data": map[string]interface{}{
			"user_id": userID,
			"status":  status,
		},
	})
	if err != nil {
		return
	}
	select {
	case h.Broadcast <- payload:
	default:
	}
}

// SetClientRoom safely assigns a RoomID to a connected client
func (h *Hub) SetClientRoom(userID int, roomID string) {
	h.mu.Lock()
	var changed bool
	if client, ok := h.Clients[userID]; ok {
		changed = client.RoomID != roomID
		client.RoomID = roomID
	}
	h.mu.Unlock()

	if changed {
		status := "online"
		if roomID != "" {
			status = "in_match"
		}
		h.broadcastPresence(userID, status)
	}
}

// ClearRoom clears RoomID for all connected clients currently in roomID
func (h *Hub) ClearRoom(roomID string) {
	h.mu.Lock()
	var cleared []int
	for _, client := range h.Clients {
		if client.RoomID == roomID {
			client.RoomID = ""
			cleared = append(cleared, client.UserID)
		}
	}
	h.mu.Unlock()

	for _, uid := range cleared {
		h.broadcastPresence(uid, "online")
	}
}

// SendToClient sends a message to a specific client (locally + across replicas via Redis Pub/Sub)
func (h *Hub) SendToClient(userID int, message []byte) {
	if !h.sendToClientLocal(userID, message) {
		h.publishEvent(pubSubEnvelope{
			TargetType: "user",
			UserID:     userID,
			Payload:    message,
		})
	}
}

func (h *Hub) sendToClientLocal(userID int, message []byte) bool {
	h.mu.RLock()
	client, ok := h.Clients[userID]
	h.mu.RUnlock()

	if !ok {
		return false
	}
	if !client.TrySend(message) {
		log.Printf("Failed to send message to client %d", userID)
	}
	return true
}

// SendToRoom sends a message to all clients in a room (locally + across replicas via Redis Pub/Sub)
func (h *Hub) SendToRoom(roomID string, message []byte) {
	h.sendToRoomLocal(roomID, message)
	h.publishEvent(pubSubEnvelope{
		TargetType: "room",
		RoomID:     roomID,
		Payload:    message,
	})
}

func (h *Hub) sendToRoomLocal(roomID string, message []byte) {
	h.mu.RLock()
	targets := make([]*Client, 0, 2)
	for _, client := range h.Clients {
		if client.RoomID == roomID {
			targets = append(targets, client)
		}
	}
	h.mu.RUnlock()

	for _, client := range targets {
		if !client.TrySend(message) {
			log.Printf("Failed to send message to client %d in room %s", client.UserID, roomID)
		}
	}
}

// ReadPump pumps messages from the websocket connection to the hub
func (c *Client) ReadPump(handler func(*Client, Message)) {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		return c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	})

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
			c.SendError("Invalid message format")
			continue
		}

		handler(c, msg)
	}
}

// WritePump pumps messages from the hub to the websocket connection with periodic ping heartbeats
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Write error: %v", err)
				return
			}

		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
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

	c.TrySend(msgBytes)
	return nil
}

// SendError sends an error message to the client
func (c *Client) SendError(errorMsg string) {
	_ = c.SendMessage(MsgTypeError, map[string]string{"error": errorMsg})
}

// GetOnlineSummary returns live WebSocket connection counts and online user IDs.
func (h *Hub) GetOnlineSummary() (onlineCount int, inMatchCount int, onlineUserIDs map[int]bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	onlineUserIDs = make(map[int]bool, len(h.Clients))
	for uid, client := range h.Clients {
		onlineUserIDs[uid] = true
		onlineCount++
		if client.RoomID != "" {
			inMatchCount++
		}
	}
	return onlineCount, inMatchCount, onlineUserIDs
}
