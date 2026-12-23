package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/yordanos-habtamu/quizapp/internal/auth"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

type WebSocketHandler struct {
	hub                *game.Hub
	matchmakingService *game.MatchmakingService
	gameRoomService    *game.GameRoomService
	challengeService   *game.ChallengeService
	lobbyService       *game.LobbyService
	authService        *auth.AuthService
	userService        *users.UserService
	upgrader           websocket.Upgrader
}

func NewWebSocketHandler(
	hub *game.Hub,
	matchmaking *game.MatchmakingService,
	gameRoom *game.GameRoomService,
	challengeService *game.ChallengeService,
	lobbyService *game.LobbyService,
	authService *auth.AuthService,
	userService *users.UserService,
	allowedOrigins []string,
) *WebSocketHandler {
	originsCopy := append([]string(nil), allowedOrigins...)

	return &WebSocketHandler{
		hub:                hub,
		matchmakingService: matchmaking,
		gameRoomService:    gameRoom,
		challengeService:   challengeService,
		lobbyService:       lobbyService,
		authService:        authService,
		userService:        userService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return IsOriginAllowed(r.Header.Get("Origin"), originsCopy)
			},
		},
	}
}

// HandleWebSocket upgrades HTTP to WebSocket
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - no token provided"})
		return
	}

	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		log.Printf("Invalid token: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	userID := claims.UserID
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &game.Client{
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Hub:    h.hub,
		UserID: userID,
	}

	h.hub.Register <- client

	go client.WritePump()
	go client.ReadPump(h.handleMessage)
}

func (h *WebSocketHandler) handleMessage(client *game.Client, msg game.Message) {
	switch msg.Type {
	case game.MsgTypeJoinQueue:
		h.handleJoinQueue(client, msg.Data)
	case game.MsgTypeLeaveQueue:
		h.handleLeaveQueue(client, msg.Data)
	case game.MsgTypeAnswer:
		h.handleAnswer(client, msg.Data)
	case game.MsgTypeLeaveMatch:
		h.handleLeaveMatch(client, msg.Data)
	case game.MsgTypeStartSolo:
		h.handleStartSolo(client, msg.Data)
	case game.MsgTypeStartBotMatch:
		h.handleStartBotMatch(client, msg.Data)
	case game.MsgTypeRejoinMatch:
		h.handleRejoinMatch(client, msg.Data)
	case game.MsgTypeChallengeSend:
		h.handleChallengeSend(client, msg.Data)
	case game.MsgTypeChallengeAccept:
		h.handleChallengeAccept(client, msg.Data)
	case game.MsgTypeChallengeDecline:
		h.handleChallengeDecline(client, msg.Data)
	case game.MsgTypeRoomCreate:
		h.handleRoomCreate(client, msg.Data)
	case game.MsgTypeRoomJoin:
		h.handleRoomJoin(client, msg.Data)
	case game.MsgTypeRoomReady:
		h.handleRoomReady(client, msg.Data)
	case game.MsgTypeRoomLeave:
		h.handleRoomLeave(client, msg.Data)
	case game.MsgTypeRoomStart:
		h.handleRoomStart(client, msg.Data)
	case game.MsgTypeEmote:
		h.handleEmote(client, msg.Data)
	default:
		client.SendError("Unknown message type")
	}
}

type JoinQueueData struct {
	QuizID int `json:"quiz_id"`
}

func (h *WebSocketHandler) handleJoinQueue(client *game.Client, data json.RawMessage) {
	var queueData JoinQueueData
	if err := json.Unmarshal(data, &queueData); err != nil || queueData.QuizID <= 0 {
		client.SendError("Invalid join_queue data")
		return
	}

	userLevel := 1
	userElo := game.DefaultEloRating
	if h.userService != nil {
		if user, err := h.userService.GetUserByID(client.UserID); err == nil {
			if user.Level > 0 {
				userLevel = user.Level
			}
			if user.EloRating > 0 {
				userElo = user.EloRating
			}
		}
	}

	if err := h.matchmakingService.JoinQueueWithElo(client.UserID, queueData.QuizID, userLevel, userElo); err != nil {
		client.SendError("Failed to join queue")
		return
	}

	_ = client.SendMessage("queued", map[string]interface{}{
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

	_ = h.matchmakingService.LeaveQueue(client.UserID, queueData.QuizID)
	_ = client.SendMessage("queue_left", map[string]string{"status": "ok"})
}

type AnswerData struct {
	MatchID     string `json:"match_id"`
	AnswerIndex int    `json:"answer_index"`
}

func (h *WebSocketHandler) handleAnswer(client *game.Client, data json.RawMessage) {
	var answerData AnswerData
	if err := json.Unmarshal(data, &answerData); err != nil || answerData.MatchID == "" {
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

	matchID := matchData.MatchID
	if matchID == "" {
		matchID = h.hub.GetClientRoom(client.UserID)
	}

	h.hub.SetClientRoom(client.UserID, "")
	if matchID != "" {
		go h.gameRoomService.HandlePlayerDisconnect(matchID, client.UserID)
	}
	_ = client.SendMessage("match_left", map[string]string{"status": "ok"})
}

func (h *WebSocketHandler) handleStartSolo(client *game.Client, data json.RawMessage) {
	var req struct {
		QuizID int `json:"quiz_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.QuizID <= 0 {
		client.SendError("Invalid quiz_id for solo mode")
		return
	}
	h.matchmakingService.LeaveAllQueues(client.UserID)
	if _, err := h.gameRoomService.StartSoloMatch(client.UserID, req.QuizID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleStartBotMatch(client *game.Client, data json.RawMessage) {
	var req struct {
		QuizID int `json:"quiz_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.QuizID <= 0 {
		client.SendError("Invalid quiz_id for bot match")
		return
	}
	h.matchmakingService.LeaveAllQueues(client.UserID)
	if _, err := h.gameRoomService.StartBotMatch(client.UserID, req.QuizID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleRejoinMatch(client *game.Client, data json.RawMessage) {
	var req struct {
		MatchID string `json:"match_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.MatchID == "" {
		client.SendError("Invalid match_id for rejoin")
		return
	}
	if err := h.gameRoomService.RejoinMatch(req.MatchID, client.UserID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleChallengeSend(client *game.Client, data json.RawMessage) {
	var req struct {
		ToUserID  int  `json:"to_user_id"`
		QuizID    int  `json:"quiz_id"`
		IsRematch bool `json:"is_rematch"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		client.SendError("Invalid challenge payload")
		return
	}
	if _, err := h.challengeService.SendChallenge(client.UserID, req.ToUserID, req.QuizID, req.IsRematch); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleChallengeAccept(client *game.Client, data json.RawMessage) {
	var req struct {
		ChallengeID string `json:"challenge_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.ChallengeID == "" {
		client.SendError("Invalid challenge_id")
		return
	}
	if _, err := h.challengeService.AcceptChallenge(req.ChallengeID, client.UserID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleChallengeDecline(client *game.Client, data json.RawMessage) {
	var req struct {
		ChallengeID string `json:"challenge_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.ChallengeID == "" {
		client.SendError("Invalid challenge_id")
		return
	}
	_ = h.challengeService.DeclineChallenge(req.ChallengeID, client.UserID)
}

func (h *WebSocketHandler) handleRoomCreate(client *game.Client, data json.RawMessage) {
	var req struct {
		QuizID int  `json:"quiz_id"`
		ClubID *int `json:"club_id"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.QuizID <= 0 {
		client.SendError("Invalid room_create data")
		return
	}
	if _, err := h.lobbyService.CreateLobby(client.UserID, req.QuizID, req.ClubID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleRoomJoin(client *game.Client, data json.RawMessage) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.Code == "" {
		client.SendError("Invalid room code")
		return
	}
	if _, err := h.lobbyService.JoinLobby(req.Code, client.UserID); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleRoomReady(client *game.Client, data json.RawMessage) {
	var req struct {
		Code  string `json:"code"`
		Ready bool   `json:"ready"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.Code == "" {
		client.SendError("Invalid room_ready data")
		return
	}
	if _, err := h.lobbyService.SetReady(req.Code, client.UserID, req.Ready); err != nil {
		client.SendError(err.Error())
	}
}

func (h *WebSocketHandler) handleRoomLeave(client *game.Client, data json.RawMessage) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &req); err == nil && req.Code != "" {
		h.lobbyService.LeaveLobby(req.Code, client.UserID)
	}
}

func (h *WebSocketHandler) handleRoomStart(client *game.Client, data json.RawMessage) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &req); err != nil || req.Code == "" {
		client.SendError("Invalid room code")
		return
	}
	if _, err := h.lobbyService.StartLobby(req.Code, client.UserID); err != nil {
		client.SendError(err.Error())
	}
}

var allowedEmotes = map[string]bool{
	"👏": true, "🔥": true, "😱": true, "😂": true, "🧠": true, "GG": true,
}

func (h *WebSocketHandler) handleEmote(client *game.Client, data json.RawMessage) {
	var req struct {
		MatchID string `json:"match_id"`
		Emote   string `json:"emote"`
	}
	if err := json.Unmarshal(data, &req); err != nil || !allowedEmotes[req.Emote] {
		return
	}
	roomID := h.hub.GetClientRoom(client.UserID)
	if roomID == "" || (req.MatchID != "" && req.MatchID != roomID) {
		return
	}

	username := "Player"
	if h.userService != nil {
		if u, err := h.userService.GetPublicUserByID(client.UserID); err == nil && u.Username != "" {
			username = u.Username
		}
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"type": game.MsgTypeEmote,
		"data": map[string]interface{}{
			"user_id":  client.UserID,
			"username": username,
			"emote":    req.Emote,
		},
	})
	h.hub.SendToRoom(roomID, payload)
}
