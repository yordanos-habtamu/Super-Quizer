package game

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

const redisWSPubSubChannel = "quizmaster:ws:events"

type pubSubEnvelope struct {
	Origin     string          `json:"origin"`
	TargetType string          `json:"target_type"` // "room", "user", "broadcast"
	RoomID     string          `json:"room_id,omitempty"`
	UserID     int             `json:"user_id,omitempty"`
	Payload    json.RawMessage `json:"payload"`
}

// EnableRedisPubSub bridges Hub deliveries across multiple Go backend replicas using Redis Pub/Sub.
func (h *Hub) EnableRedisPubSub(ctx context.Context, client *redis.Client) {
	if client == nil {
		return
	}
	h.redisPubSub = client

	sub := client.Subscribe(ctx, redisWSPubSubChannel)
	go func() {
		defer sub.Close()
		ch := sub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				var env pubSubEnvelope
				if err := json.Unmarshal([]byte(msg.Payload), &env); err != nil {
					continue
				}
				// Skip messages originated by this replica (already delivered locally)
				if env.Origin == h.instanceID {
					continue
				}
				switch env.TargetType {
				case "room":
					h.sendToRoomLocal(env.RoomID, env.Payload)
				case "user":
					h.sendToClientLocal(env.UserID, env.Payload)
				case "broadcast":
					select {
					case h.Broadcast <- env.Payload:
					default:
					}
				}
			}
		}
	}()

	slog.Info("Redis Pub/Sub WebSocket bridge enabled", "instance_id", h.instanceID)
}

func (h *Hub) publishEvent(env pubSubEnvelope) {
	if h.redisPubSub == nil {
		return
	}
	env.Origin = h.instanceID
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	_ = h.redisPubSub.Publish(context.Background(), redisWSPubSubChannel, data).Err()
}
