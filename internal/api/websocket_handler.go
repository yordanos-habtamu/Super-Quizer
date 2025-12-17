package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/yordanos-habtamu/quizapp/internal/auth"
	"github.com/yordanos-habtamu/quizapp/internal/game"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

type WebSocketHandler struct {
	hub                *game.Hub
	matchmakingService *game.MatchmakingService
	gameRoomService    *game.GameRoomService
	authService        *auth.AuthService
}

func NewWebSocketHandler(hub *game.Hub, matchmaking *game.MatchmakingService, gameRoom *game.GameRoomService, authService *auth.AuthService) *WebSocketHandler {
	return &WebSocketHandler{
		hub:                hub,
		matchmakingService: matchmaking,
		gameRoomService:    gameRoom,
		authService:        authService,
	}
}

// HandleWebSocket upgrades HTTP to WebSocket
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Get token from query parameter (browsers can't set headers on WebSocket)
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - no token provided"})
		return
	}

	// Validate token and extract real user ID from claims
	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		log.Printf("Invalid token: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	// Use real user ID from JWT claims
	userID := claims.UserID
	log.Printf("WebSocket authenticated: UserID=%d, Username=%s", userID, claims.Username)

	// Upgrade connection
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Create client
	client := &game.Client{
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Hub:    h.hub,
		UserID: userID,
	}

	// Register client
	h.hub.Register <- client

	log.Printf("WebSocket client connected: UserID=%d", userID)

	// Start read/write pumps
	go client.WritePump()
	go client.ReadPump(h.handleMessage)
}

// handleMessage processes incoming WebSocket messages
func (h *WebSocketHandler) handleMessage(client *game.Client, msg game.Message) {
	log.Printf("Received WebSocket message - Type: %s, UserID: %d", msg.Type, client.UserID)

	switch msg.Type {
	case game.MsgTypeJoinQueue:
		log.Printf("Processing join_queue for UserID: %d", client.UserID)
		h.handleJoinQueue(client, msg.Data)
	case game.MsgTypeLeaveQueue:
		h.handleLeaveQueue(client, msg.Data)
	case game.MsgTypeAnswer:
		h.handleAnswer(client, msg.Data)
	case game.MsgTypeLeaveMatch:
		h.handleLeaveMatch(client, msg.Data)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
		client.SendError("Unknown message type")
	}
}

type JoinQueueData struct {
	QuizID int `json:"quiz_id"`
	Level  int `json:"level"`
}

func (h *WebSocketHandler) handleJoinQueue(client *game.Client, data json.RawMessage) {
	var queueData JoinQueueData
	if err := json.Unmarshal(data, &queueData); err != nil {
		client.SendError("Invalid join_queue data")
		return
	}

	err := h.matchmakingService.JoinQueue(client.UserID, queueData.QuizID, queueData.Level)
	if err != nil {
		client.SendError("Failed to join queue")
		return
	}

	client.SendMessage("queued", map[string]interface{}{
		"status":  "waiting",
		"quiz_id": queueData.QuizID,
	})
}

type LeaveQueueData struct {
	QuizID int `json:"quiz_id"`
}

func (h *WebSocketHandler) handleLeaveQueue(client *game.Client, data json.RawMessage) {
	var queueData LeaveQueueData
	if err := json.Unmarshal(data, &queueData); err != nil {
		client.SendError("Invalid leave_queue data")
		return
	}

	h.matchmakingService.LeaveQueue(client.UserID, queueData.QuizID)
	client.SendMessage("queue_left", map[string]string{"status": "ok"})
}

type AnswerData struct {
	MatchID     string `json:"match_id"`
	AnswerIndex int    `json:"answer_index"`
}

func (h *WebSocketHandler) handleAnswer(client *game.Client, data json.RawMessage) {
	var answerData AnswerData
	if err := json.Unmarshal(data, &answerData); err != nil {
		client.SendError("Invalid answer data")
		return
	}

	h.gameRoomService.ReceiveAnswer(answerData.MatchID, client.UserID, answerData.AnswerIndex)
}

type LeaveMatchData struct {
	MatchID string `json:"match_id"`
}

func (h *WebSocketHandler) handleLeaveMatch(client *game.Client, data json.RawMessage) {
	var matchData LeaveMatchData
	if err := json.Unmarshal(data, &matchData); err != nil {
		client.SendError("Invalid leave_match data")
		return
	}

	client.RoomID = ""
	client.SendMessage("match_left", map[string]string{"status": "ok"})
}
