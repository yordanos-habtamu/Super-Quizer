package clubs

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

var (
	ErrClubNotFound = errors.New("club not found")
	ErrForbidden    = errors.New("insufficient permissions")
)

type Club struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     int       `json:"owner_id"`
	Avatar      string    `json:"avatar"`
	Visibility  string    `json:"visibility"`
	InviteCode  string    `json:"invite_code,omitempty"`
	MemberCount int       `json:"member_count"`
	IsMember    bool      `json:"is_member,omitempty"`
	UserRole    string    `json:"user_role,omitempty"`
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
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"max=500"`
	Avatar      string `json:"avatar" binding:"max=255"`
	Visibility  string `json:"visibility"` // public or private
}

type ClubUpdate struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"max=500"`
	Avatar      string `json:"avatar" binding:"max=255"`
	Visibility  string `json:"visibility"`
}

type ClubsService struct {
	DB *sql.DB
}

func generateInviteCode() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return strings.ToUpper(time.Now().Format("15040500"))
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

func normalizeVisibility(v string) string {
	if strings.ToLower(strings.TrimSpace(v)) == "private" {
		return "private"
	}
	return "public"
}

// CreateClub creates a new club and adds the creator as owner
func (s *ClubsService) CreateClub(ownerID int, clubData ClubCreate) (*Club, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	visibility := normalizeVisibility(clubData.Visibility)
	inviteCode := generateInviteCode()

	query := `
		INSERT INTO clubs (name, description, owner_id, avatar, visibility, invite_code)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	club := &Club{
		Name:        strings.TrimSpace(clubData.Name),
		Description: strings.TrimSpace(clubData.Description),
		OwnerID:     ownerID,
		Avatar:      strings.TrimSpace(clubData.Avatar),
		Visibility:  visibility,
		InviteCode:  inviteCode,
		IsMember:    true,
		UserRole:    "owner",
	}

	err = tx.QueryRow(query, club.Name, club.Description, club.OwnerID, club.Avatar, club.Visibility, club.InviteCode).
		Scan(&club.ID, &club.CreatedAt)
	if err != nil {
		return nil, err
	}

	memberQuery := `INSERT INTO club_members (club_id, user_id, role) VALUES ($1, $2, 'owner')`
	if _, err = tx.Exec(memberQuery, club.ID, ownerID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	club.MemberCount = 1
	return club, nil
}

// ListPublicClubs browses/searches public clubs with membership info for viewerID.
func (s *ClubsService) ListPublicClubs(viewerID int, search string, limit, offset int) ([]Club, error) {
	pattern := ""
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		pattern = "%" + trimmed + "%"
	}

	query := `
		SELECT c.id, c.name, COALESCE(c.description, ''), c.owner_id, COALESCE(c.avatar, ''),
		       c.visibility, c.created_at,
		       COUNT(DISTINCT cm.id) as member_count,
		       COALESCE(MAX(CASE WHEN cm.user_id = $1 THEN cm.role END), '') as user_role
		FROM clubs c
		LEFT JOIN club_members cm ON c.id = cm.club_id
		WHERE c.visibility = 'public'
		  AND ($2 = '' OR c.name ILIKE $2 OR COALESCE(c.description, '') ILIKE $2)
		GROUP BY c.id
		ORDER BY member_count DESC, c.created_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := s.DB.Query(query, viewerID, pattern, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Club{}
	for rows.Next() {
		club := Club{}
		if err := rows.Scan(
			&club.ID, &club.Name, &club.Description, &club.OwnerID,
			&club.Avatar, &club.Visibility, &club.CreatedAt,
			&club.MemberCount, &club.UserRole,
		); err != nil {
			return nil, err
		}
		club.IsMember = club.UserRole != ""
		list = append(list, club)
	}
	return list, nil
}

// GetClub retrieves a club by ID along with viewer membership info
func (s *ClubsService) GetClub(clubID int, viewerID int) (*Club, error) {
	query := `
		SELECT c.id, c.name, COALESCE(c.description, ''), c.owner_id, COALESCE(c.avatar, ''),
		       c.visibility, COALESCE(c.invite_code, ''), c.created_at,
		       COUNT(DISTINCT cm.id) as member_count,
		       COALESCE(MAX(CASE WHEN cm.user_id = $2 THEN cm.role END), '') as user_role
		FROM clubs c
		LEFT JOIN club_members cm ON c.id = cm.club_id
		WHERE c.id = $1
		GROUP BY c.id
	`

	club := &Club{}
	var inviteCode string
	err := s.DB.QueryRow(query, clubID, viewerID).Scan(
		&club.ID, &club.Name, &club.Description, &club.OwnerID,
		&club.Avatar, &club.Visibility, &inviteCode, &club.CreatedAt,
		&club.MemberCount, &club.UserRole,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrClubNotFound
		}
		return nil, err
	}

	club.IsMember = club.UserRole != ""
	// Only expose invite code to existing members
	if club.IsMember {
		club.InviteCode = inviteCode
	}
	return club, nil
}

// UpdateClub updates club metadata (owner or admin)
func (s *ClubsService) UpdateClub(clubID, actorID int, updates ClubUpdate) (*Club, error) {
	role, err := s.getMemberRole(clubID, actorID)
	if err != nil || (role != "owner" && role != "admin") {
		return nil, ErrForbidden
	}

	visibility := normalizeVisibility(updates.Visibility)
	_, err = s.DB.Exec(
		`UPDATE clubs SET name = $1, description = $2, avatar = $3, visibility = $4 WHERE id = $5`,
		strings.TrimSpace(updates.Name), strings.TrimSpace(updates.Description),
		strings.TrimSpace(updates.Avatar), visibility, clubID,
	)
	if err != nil {
		return nil, err
	}

	return s.GetClub(clubID, actorID)
}

// DeleteClub deletes a club (owner only)
func (s *ClubsService) DeleteClub(clubID, actorID int) error {
	result, err := s.DB.Exec(`DELETE FROM clubs WHERE id = $1 AND owner_id = $2`, clubID, actorID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrForbidden
	}
	return nil
}

// JoinClub adds a user to a public club
func (s *ClubsService) JoinClub(clubID int, userID int) error {
	var visibility string
	if err := s.DB.QueryRow(`SELECT visibility FROM clubs WHERE id = $1`, clubID).Scan(&visibility); err != nil {
		if err == sql.ErrNoRows {
			return ErrClubNotFound
		}
		return err
	}
	if visibility == "private" {
		return errors.New("this club is private; join using an invite code")
	}

	return s.addMember(clubID, userID)
}

// JoinClubByCode adds a user to any club (public or private) matching inviteCode
func (s *ClubsService) JoinClubByCode(inviteCode string, userID int) (*Club, error) {
	code := strings.ToUpper(strings.TrimSpace(inviteCode))
	if code == "" {
		return nil, errors.New("invite code is required")
	}

	var clubID int
	if err := s.DB.QueryRow(`SELECT id FROM clubs WHERE invite_code = $1`, code).Scan(&clubID); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrClubNotFound
		}
		return nil, err
	}

	if err := s.addMember(clubID, userID); err != nil {
		return nil, err
	}

	return s.GetClub(clubID, userID)
}

func (s *ClubsService) addMember(clubID, userID int) error {
	var exists bool
	if err := s.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM club_members WHERE club_id = $1 AND user_id = $2)`,
		clubID, userID,
	).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return errors.New("already a member of this club")
	}

	_, err := s.DB.Exec(`INSERT INTO club_members (club_id, user_id, role) VALUES ($1, $2, 'member')`, clubID, userID)
	return err
}

// LeaveClub removes a user from a club
func (s *ClubsService) LeaveClub(clubID int, userID int) error {
	var ownerID int
	err := s.DB.QueryRow("SELECT owner_id FROM clubs WHERE id = $1", clubID).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrClubNotFound
		}
		return err
	}
	if ownerID == userID {
		return errors.New("owner cannot leave the club; delete the club instead")
	}

	result, err := s.DB.Exec(`DELETE FROM club_members WHERE club_id = $1 AND user_id = $2`, clubID, userID)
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

// UpdateMemberRole promotes/demotes a club member (owner only)
func (s *ClubsService) UpdateMemberRole(clubID, actorID, targetUserID int, newRole string) error {
	if newRole != "admin" && newRole != "member" {
		return errors.New("role must be 'admin' or 'member'")
	}

	actorRole, err := s.getMemberRole(clubID, actorID)
	if err != nil || actorRole != "owner" {
		return ErrForbidden
	}
	if actorID == targetUserID {
		return errors.New("cannot change owner role")
	}

	res, err := s.DB.Exec(
		`UPDATE club_members SET role = $1 WHERE club_id = $2 AND user_id = $3 AND role <> 'owner'`,
		newRole, clubID, targetUserID,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("member not found")
	}
	return nil
}

// RemoveMember kicks a member from a club (owner can kick admins/members; admin can kick members)
func (s *ClubsService) RemoveMember(clubID, actorID, targetUserID int) error {
	actorRole, err := s.getMemberRole(clubID, actorID)
	if err != nil || (actorRole != "owner" && actorRole != "admin") {
		return ErrForbidden
	}
	targetRole, err := s.getMemberRole(clubID, targetUserID)
	if err != nil {
		return errors.New("member not found")
	}
	if targetRole == "owner" || (actorRole == "admin" && targetRole == "admin") {
		return ErrForbidden
	}

	_, err = s.DB.Exec(`DELETE FROM club_members WHERE club_id = $1 AND user_id = $2`, clubID, targetUserID)
	return err
}

func (s *ClubsService) getMemberRole(clubID, userID int) (string, error) {
	var role string
	err := s.DB.QueryRow(`SELECT role FROM club_members WHERE club_id = $1 AND user_id = $2`, clubID, userID).Scan(&role)
	return role, err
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
		SELECT c.id, c.name, COALESCE(c.description, ''), c.owner_id, COALESCE(c.avatar, ''),
		       c.visibility, COALESCE(c.invite_code, ''), c.created_at,
		       COUNT(cm2.id) as member_count,
		       cm.role as user_role
		FROM clubs c
		JOIN club_members cm ON c.id = cm.club_id AND cm.user_id = $1
		LEFT JOIN club_members cm2 ON c.id = cm2.club_id
		GROUP BY c.id, cm.role
		ORDER BY c.created_at DESC
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clubs := []Club{}
	for rows.Next() {
		club := Club{IsMember: true}
		err := rows.Scan(
			&club.ID, &club.Name, &club.Description, &club.OwnerID,
			&club.Avatar, &club.Visibility, &club.InviteCode, &club.CreatedAt,
			&club.MemberCount, &club.UserRole,
		)
		if err != nil {
			return nil, err
		}
		clubs = append(clubs, club)
	}

	return clubs, nil
}
