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
	Presence   string    `json:"presence,omitempty"` // online, in_match, offline
	IsReceiver bool      `json:"is_receiver"`        // true if this user received the request
	CreatedAt  time.Time `json:"created_at"`
}

type FriendsService struct {
	DB *sql.DB
}

var ErrUserNotFound = errors.New("user not found")

// SendFriendRequestByUsername looks up a user by username and sends a friend request
func (s *FriendsService) SendFriendRequestByUsername(userID int, username string) error {
	var friendID int
	query := `SELECT id FROM users WHERE username = $1`
	if err := s.DB.QueryRow(query, username).Scan(&friendID); err != nil {
		if err == sql.ErrNoRows {
			return ErrUserNotFound
		}
		return err
	}

	return s.SendFriendRequest(userID, friendID)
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

// AcceptFriendRequest accepts a friend request and returns the requester's user ID
func (s *FriendsService) AcceptFriendRequest(requestID int, userID int) (int, error) {
	// Verify the request is for this user
	var friendID int
	checkQuery := `SELECT user_id FROM friends WHERE id = $1 AND friend_id = $2 AND status = 'pending'`
	err := s.DB.QueryRow(checkQuery, requestID, userID).Scan(&friendID)
	if err != nil {
		return 0, errors.New("friend request not found")
	}

	query := `UPDATE friends SET status = 'accepted' WHERE id = $1`
	if _, err = s.DB.Exec(query, requestID); err != nil {
		return 0, err
	}
	return friendID, nil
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

// BlockUser blocks targetUserID (removing any existing friendship/request in either direction first).
func (s *FriendsService) BlockUser(userID, targetUserID int) error {
	if userID == targetUserID {
		return errors.New("cannot block yourself")
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`DELETE FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`,
		userID, targetUserID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'blocked')`,
		userID, targetUserID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// UnblockUser removes a block created by userID against targetUserID.
func (s *FriendsService) UnblockUser(userID, targetUserID int) error {
	res, err := s.DB.Exec(
		`DELETE FROM friends WHERE user_id = $1 AND friend_id = $2 AND status = 'blocked'`,
		userID, targetUserID,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("blocked user not found")
	}
	return nil
}

// GetBlockedUsers lists users blocked by userID.
func (s *FriendsService) GetBlockedUsers(userID int) ([]Friend, error) {
	query := `
		SELECT f.id, f.friend_id, u.username, u.avatar, u.level, u.rank, f.status, f.created_at
		FROM friends f
		JOIN users u ON f.friend_id = u.id
		WHERE f.user_id = $1 AND f.status = 'blocked'
		ORDER BY f.created_at DESC
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blocked := []Friend{}
	for rows.Next() {
		var f Friend
		if err := rows.Scan(
			&f.ID, &f.FriendID, &f.Username, &f.Avatar,
			&f.Level, &f.Rank, &f.Status, &f.CreatedAt,
		); err != nil {
			return nil, err
		}
		blocked = append(blocked, f)
	}
	return blocked, nil
}
