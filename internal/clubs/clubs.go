package clubs

import (
	"database/sql"
	"errors"
	"time"
)

type Club struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     int       `json:"owner_id"`
	Avatar      string    `json:"avatar"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type ClubMember struct {
	ID       int       `json:"id"`
	ClubID   int       `json:"club_id"`
	UserID   int       `json:"user_id"`
	Username string    `json:"username"`
	Avatar   string    `json:"avatar"`
	Level    int       `json:"level"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type ClubCreate struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Avatar      string `json:"avatar"`
}

type ClubsService struct {
	DB *sql.DB
}

// CreateClub creates a new club
func (s *ClubsService) CreateClub(ownerID int, clubData ClubCreate) (*Club, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Create club
	query := `
		INSERT INTO clubs (name, description, owner_id, avatar)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	club := &Club{
		Name:        clubData.Name,
		Description: clubData.Description,
		OwnerID:     ownerID,
		Avatar:      clubData.Avatar,
	}

	err = tx.QueryRow(query, club.Name, club.Description, club.OwnerID, club.Avatar).
		Scan(&club.ID, &club.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Add owner as member
	memberQuery := `INSERT INTO club_members (club_id, user_id, role) VALUES ($1, $2, 'owner')`
	_, err = tx.Exec(memberQuery, club.ID, ownerID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	club.MemberCount = 1
	return club, nil
}

// GetClub retrieves a club by ID
func (s *ClubsService) GetClub(clubID int) (*Club, error) {
	query := `
		SELECT c.id, c.name, c.description, c.owner_id, c.avatar, c.created_at,
		       COUNT(cm.id) as member_count
		FROM clubs c
		LEFT JOIN club_members cm ON c.id = cm.club_id
		WHERE c.id = $1
		GROUP BY c.id
	`

	club := &Club{}
	err := s.DB.QueryRow(query, clubID).Scan(
		&club.ID, &club.Name, &club.Description, &club.OwnerID,
		&club.Avatar, &club.CreatedAt, &club.MemberCount,
	)
	if err != nil {
		return nil, err
	}

	return club, nil
}

// JoinClub adds a user to a club
func (s *ClubsService) JoinClub(clubID int, userID int) error {
	// Check if already a member
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM club_members WHERE club_id = $1 AND user_id = $2)`
	err := s.DB.QueryRow(checkQuery, clubID, userID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("already a member of this club")
	}

	query := `INSERT INTO club_members (club_id, user_id, role) VALUES ($1, $2, 'member')`
	_, err = s.DB.Exec(query, clubID, userID)
	return err
}

// LeaveClub removes a user from a club
func (s *ClubsService) LeaveClub(clubID int, userID int) error {
	// Cannot leave if you're the owner
	var ownerID int
	err := s.DB.QueryRow("SELECT owner_id FROM clubs WHERE id = $1", clubID).Scan(&ownerID)
	if err != nil {
		return err
	}
	if ownerID == userID {
		return errors.New("owner cannot leave the club")
	}

	query := `DELETE FROM club_members WHERE club_id = $1 AND user_id = $2`
	result, err := s.DB.Exec(query, clubID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("not a member of this club")
	}

	return nil
}

// GetClubMembers retrieves all members of a club
func (s *ClubsService) GetClubMembers(clubID int) ([]ClubMember, error) {
	query := `
		SELECT cm.id, cm.club_id, cm.user_id, u.username, u.avatar, u.level, cm.role, cm.joined_at
		FROM club_members cm
		JOIN users u ON cm.user_id = u.id
		WHERE cm.club_id = $1
		ORDER BY 
			CASE cm.role 
				WHEN 'owner' THEN 1
				WHEN 'admin' THEN 2
				ELSE 3
			END,
			cm.joined_at
	`

	rows, err := s.DB.Query(query, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []ClubMember{}
	for rows.Next() {
		member := ClubMember{}
		err := rows.Scan(
			&member.ID, &member.ClubID, &member.UserID, &member.Username,
			&member.Avatar, &member.Level, &member.Role, &member.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, nil
}

// GetUserClubs retrieves all clubs a user is a member of
func (s *ClubsService) GetUserClubs(userID int) ([]Club, error) {
	query := `
		SELECT c.id, c.name, c.description, c.owner_id, c.avatar, c.created_at,
		       COUNT(cm2.id) as member_count
		FROM clubs c
		JOIN club_members cm ON c.id = cm.club_id
		LEFT JOIN club_members cm2 ON c.id = cm2.club_id
		WHERE cm.user_id = $1
		GROUP BY c.id
		ORDER BY c.created_at DESC
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clubs := []Club{}
	for rows.Next() {
		club := Club{}
		err := rows.Scan(
			&club.ID, &club.Name, &club.Description, &club.OwnerID,
			&club.Avatar, &club.CreatedAt, &club.MemberCount,
		)
		if err != nil {
			return nil, err
		}
		clubs = append(clubs, club)
	}

	return clubs, nil
}
