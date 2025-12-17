package users

import (
	"database/sql"
	"errors"
	"time"
)

type Friend struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	FriendID   int       `json:"friend_id"`
	Username   string    `json:"username"`
	Avatar     string    `json:"avatar"`
	Level      int       `json:"level"`
	Rank       string    `json:"rank"`
	Status     string    `json:"status"`
	IsReceiver bool      `json:"is_receiver"` // true if this user received the request
	CreatedAt  time.Time `json:"created_at"`
}

type FriendsService struct {
	DB *sql.DB
}

// SendFriendRequest sends a friend request
func (s *FriendsService) SendFriendRequest(userID, friendID int) error {
	if userID == friendID {
		return errors.New("cannot send friend request to yourself")
	}

	// Check if friendship already exists
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1))`
	err := s.DB.QueryRow(checkQuery, userID, friendID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("friendship already exists or pending")
	}

	query := `INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'pending')`
	_, err = s.DB.Exec(query, userID, friendID)
	return err
}

// AcceptFriendRequest accepts a friend request
func (s *FriendsService) AcceptFriendRequest(requestID int, userID int) error {
	// Verify the request is for this user
	var friendID int
	checkQuery := `SELECT user_id FROM friends WHERE id = $1 AND friend_id = $2 AND status = 'pending'`
	err := s.DB.QueryRow(checkQuery, requestID, userID).Scan(&friendID)
	if err != nil {
		return errors.New("friend request not found")
	}

	query := `UPDATE friends SET status = 'accepted' WHERE id = $1`
	_, err = s.DB.Exec(query, requestID)
	return err
}

// GetFriendsList gets all accepted friends
func (s *FriendsService) GetFriendsList(userID int) ([]Friend, error) {
	query := `
		SELECT 
			f.id as friendship_id,
			CASE 
				WHEN f.user_id = $1 THEN f.friend_id
				ELSE f.user_id
			END as friend_user_id,
			CASE 
				WHEN f.user_id = $1 THEN u2.username
				ELSE u1.username
			END as username,
			CASE 
				WHEN f.user_id = $1 THEN u2.avatar
				ELSE u1.avatar
			END as avatar,
			CASE 
				WHEN f.user_id = $1 THEN u2.level
				ELSE u1.level
			END as level,
			CASE 
				WHEN f.user_id = $1 THEN u2.rank
				ELSE u1.rank
			END as rank,
			f.status,
			f.created_at
		FROM friends f
		LEFT JOIN users u1 ON f.user_id = u1.id
		LEFT JOIN users u2 ON f.friend_id = u2.id
		WHERE (f.user_id = $1 OR f.friend_id = $1) AND f.status = 'accepted'
		ORDER BY username
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	friends := []Friend{}
	for rows.Next() {
		var friend Friend
		err := rows.Scan(
			&friend.ID, &friend.FriendID, &friend.Username,
			&friend.Avatar, &friend.Level, &friend.Rank, &friend.Status, &friend.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		friends = append(friends, friend)
	}

	return friends, nil
}

// GetPendingRequests gets all pending friend requests for a user (both sent and received)
func (s *FriendsService) GetPendingRequests(userID int) ([]Friend, error) {
	query := `
		SELECT 
			f.id, 
			f.user_id,
			f.friend_id,
			CASE 
				WHEN f.friend_id = $1 THEN u1.username
				ELSE u2.username
			END as username,
			CASE 
				WHEN f.friend_id = $1 THEN u1.avatar
				ELSE u2.avatar
			END as avatar,
			CASE 
				WHEN f.friend_id = $1 THEN u1.level
				ELSE u2.level
			END as level,
			CASE 
				WHEN f.friend_id = $1 THEN u1.rank
				ELSE u2.rank
			END as rank,
			f.status,
			CASE WHEN f.friend_id = $1 THEN true ELSE false END as is_receiver,
			f.created_at
		FROM friends f
		LEFT JOIN users u1 ON f.user_id = u1.id
		LEFT JOIN users u2 ON f.friend_id = u2.id
		WHERE (f.user_id = $1 OR f.friend_id = $1) AND f.status = 'pending'
		ORDER BY f.created_at DESC
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := []Friend{}
	for rows.Next() {
		var friend Friend
		err := rows.Scan(
			&friend.ID, &friend.UserID, &friend.FriendID, &friend.Username,
			&friend.Avatar, &friend.Level, &friend.Rank, &friend.Status,
			&friend.IsReceiver, &friend.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		requests = append(requests, friend)
	}

	return requests, nil
}

// RemoveFriend removes a friendship
func (s *FriendsService) RemoveFriend(userID, friendshipID int) error {
	query := `DELETE FROM friends WHERE id = $1 AND (user_id = $2 OR friend_id = $2)`
	result, err := s.DB.Exec(query, friendshipID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("friendship not found")
	}

	return nil
}
