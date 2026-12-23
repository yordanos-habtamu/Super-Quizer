package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/yordanos-habtamu/quizapp/internal/config"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"golang.org/x/crypto/bcrypt"
)

const demoPassword = "Password123!"

type seedUserSpec struct {
	Username            string
	Email               string
	Avatar              string
	XP                  int
	TotalXP             int
	Level               int
	Rank                string
	EloRating           int
	IsAdmin             bool
	TotalCorrectAnswers int
	CurrentWinStreak    int
	LongestWinStreak    int
	DailyLoginStreak    int
	SeasonalScore       int
	Achievements        []string
}

type seedClubSpec struct {
	Name        string
	Description string
	Owner       string
	Avatar      string
	Visibility  string
	InviteCode  string
	Members     map[string]string // username -> role (owner/admin/member)
}

type seedFriendSpec struct {
	User   string
	Friend string
	Status string // accepted, pending, blocked
}

type seedQuizSpec struct {
	Title        string
	Description  string
	Category     string
	Difficulty   string
	Creator      string
	ClubName     string // optional
	IsPublic     bool
	AIGenerated  bool
	SourcePrompt string
	Questions    []quiz.Question
}

type seedMatchPlayerSpec struct {
	Username      string
	CorrectMask   []bool // length = len(questions)
	AvgResponseMs int
	EloDelta      int
}

type seedMatchSpec struct {
	RoomCode    string
	QuizTitle   string
	MatchType   string // 1v1, solo, party
	Winner      string // empty for solo or tie
	Host        string
	CompletedAt time.Duration // offset ago from now
	Players     []seedMatchPlayerSpec
}

func main() {
	reset := flag.Bool("reset", false, "Delete previously seeded hubbub demo data before seeding")
	flag.Parse()

	cfg := config.LoadConfig()
	db := cfg.DB
	defer db.Close()

	rdb := cfg.RedisClient
	if rdb != nil {
		defer rdb.Close()
	}

	users := []seedUserSpec{
		{
			Username:            "selam",
			Email:               "selam@hubbub.app",
			Avatar:              "preset:crown",
			XP:                  250,
			TotalXP:             4250,
			Level:               12,
			Rank:                "Master",
			EloRating:           1740,
			IsAdmin:             true,
			TotalCorrectAnswers: 142,
			CurrentWinStreak:    4,
			LongestWinStreak:    6,
			DailyLoginStreak:    7,
			SeasonalScore:       2450,
			Achievements: []string{
				"First Win",
				"Streak Master",
				"Quiz Creator",
				"Club Founder",
				"Trivia Expert",
				"Perfect Score",
			},
		},
		{
			Username:            "theo",
			Email:               "theo@hubbub.app",
			Avatar:              "preset:bolt",
			XP:                  400,
			TotalXP:             3900,
			Level:               10,
			Rank:                "Expert",
			EloRating:           1580,
			TotalCorrectAnswers: 115,
			CurrentWinStreak:    2,
			LongestWinStreak:    4,
			DailyLoginStreak:    5,
			SeasonalScore:       2120,
			Achievements: []string{
				"First Win",
				"Quiz Creator",
				"Club Founder",
				"Trivia Expert",
			},
		},
		{
			Username:            "priya",
			Email:               "priya@hubbub.app",
			Avatar:              "preset:brain",
			XP:                  150,
			TotalXP:             3150,
			Level:               9,
			Rank:                "Expert",
			EloRating:           1410,
			TotalCorrectAnswers: 88,
			CurrentWinStreak:    1,
			LongestWinStreak:    3,
			DailyLoginStreak:    4,
			SeasonalScore:       1780,
			Achievements: []string{
				"First Win",
				"Perfect Score",
			},
		},
		{
			Username:            "marco",
			Email:               "marco@hubbub.app",
			Avatar:              "", // showcases hubbub squircle initial 'M'
			XP:                  200,
			TotalXP:             2700,
			Level:               8,
			Rank:                "Advanced",
			EloRating:           1240,
			TotalCorrectAnswers: 64,
			CurrentWinStreak:    0,
			LongestWinStreak:    2,
			DailyLoginStreak:    2,
			SeasonalScore:       1390,
			Achievements: []string{
				"First Win",
			},
		},
		{
			Username:            "devon",
			Email:               "devon@hubbub.app",
			Avatar:              "preset:owl",
			XP:                  120,
			TotalXP:             1920,
			Level:               6,
			Rank:                "Intermediate",
			EloRating:           1160,
			TotalCorrectAnswers: 45,
			CurrentWinStreak:    1,
			LongestWinStreak:    2,
			DailyLoginStreak:    3,
			SeasonalScore:       980,
			Achievements: []string{
				"First Win",
				"Club Founder",
			},
		},
		{
			Username:            "zara",
			Email:               "zara@hubbub.app",
			Avatar:              "preset:flame",
			XP:                  50,
			TotalXP:             1450,
			Level:               5,
			Rank:                "Intermediate",
			EloRating:           1090,
			TotalCorrectAnswers: 31,
			CurrentWinStreak:    0,
			LongestWinStreak:    1,
			DailyLoginStreak:    1,
			SeasonalScore:       640,
			Achievements: []string{
				"First Win",
			},
		},
		{
			Username:            "nina",
			Email:               "nina@hubbub.app",
			Avatar:              "preset:rocket",
			XP:                  0,
			TotalXP:             0,
			Level:               1,
			Rank:                "Beginner",
			EloRating:           1000,
			TotalCorrectAnswers: 0,
			CurrentWinStreak:    0,
			LongestWinStreak:    0,
			DailyLoginStreak:    0,
			SeasonalScore:       0,
			Achievements:        []string{},
		},
	}

	if *reset {
		log.Println("Resetting previous seeded hubbub demo data...")
		if err := resetDemoData(db, users); err != nil {
			log.Fatalf("Failed to reset demo data: %v", err)
		}
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash demo password: %v", err)
	}
	passwordHash := string(hashBytes)

	// 1. Seed Users, Streaks, Achievements, and Seasonal Leaderboard
	userIDs := make(map[string]int, len(users))
	activeSeason := getActiveSeason(db)

	for _, u := range users {
		uid, err := upsertUser(db, u, passwordHash)
		if err != nil {
			log.Fatalf("Failed to seed user %s: %v", u.Username, err)
		}
		userIDs[u.Username] = uid

		if err := upsertStreak(db, uid, u); err != nil {
			log.Fatalf("Failed to seed streak for %s: %v", u.Username, err)
		}
		if err := seedUserAchievements(db, uid, u.Achievements); err != nil {
			log.Fatalf("Failed to seed achievements for %s: %v", u.Username, err)
		}
		if u.SeasonalScore > 0 {
			if err := upsertSeasonalScore(db, uid, activeSeason, u.SeasonalScore); err != nil {
				log.Fatalf("Failed to seed seasonal score for %s: %v", u.Username, err)
			}
		}
	}
	log.Printf("Seeded %d users (password: %s)", len(users), demoPassword)

	// 2. Seed Friendships (accepted, incoming pending, outgoing pending)
	friendSpecs := []seedFriendSpec{
		// selam's accepted friends (#1-#4 leaderboard circle)
		{User: "selam", Friend: "theo", Status: "accepted"},
		{User: "selam", Friend: "priya", Status: "accepted"},
		{User: "selam", Friend: "marco", Status: "accepted"},
		// Incoming friend request to selam (zara -> selam) to test Accept/Decline
		{User: "zara", Friend: "selam", Status: "pending"},
		// Outgoing friend request from selam (selam -> nina) to test Pending Sent
		{User: "selam", Friend: "nina", Status: "pending"},
		// Extra friendships among other players
		{User: "theo", Friend: "priya", Status: "accepted"},
		{User: "theo", Friend: "marco", Status: "accepted"},
		{User: "priya", Friend: "devon", Status: "accepted"},
		{User: "devon", Friend: "zara", Status: "accepted"},
		// Note: devon has NO friendship with selam so selam can test Add Friend & Block!
	}
	for _, f := range friendSpecs {
		if err := upsertFriendship(db, userIDs[f.User], userIDs[f.Friend], f.Status); err != nil {
			log.Fatalf("Failed to seed friendship %s -> %s: %v", f.User, f.Friend, err)
		}
	}
	log.Printf("Seeded %d friendships / pending requests", len(friendSpecs))

	// 3. Seed Clubs & Memberships
	clubSpecs := []seedClubSpec{
		{
			Name:        "Night Owls Trivia",
			Description: "Late-night trivia buffs who never miss a buzzer round.",
			Owner:       "selam",
			Avatar:      "🦉",
			Visibility:  "public",
			InviteCode:  "OWLS2026",
			Members: map[string]string{
				"selam": "owner",
				"theo":  "admin",
				"priya": "member",
				"marco": "member",
			},
		},
		{
			Name:        "Buzzer Beaters",
			Description: "Fast fingers, quick wits, and friendly rivalries every evening.",
			Owner:       "theo",
			Avatar:      "⚡",
			Visibility:  "public",
			InviteCode:  "BUZZ4FUN",
			Members: map[string]string{
				"theo":  "owner",
				"selam": "member",
				"zara":  "member",
			},
		},
		{
			Name:        "Science & Space Lab",
			Description: "Open club for astronomy, physics, and biology quiz lovers. Jump in!",
			Owner:       "devon",
			Avatar:      "🚀",
			Visibility:  "public",
			InviteCode:  "SPACE101",
			Members: map[string]string{
				"devon": "owner",
				"priya": "member",
			},
		},
		{
			Name:        "Secret Society of Trivia",
			Description: "Invite-only trivia guild. Use invite code TRIVIA99 to unlock!",
			Owner:       "devon",
			Avatar:      "🏰",
			Visibility:  "private",
			InviteCode:  "TRIVIA99",
			Members: map[string]string{
				"devon": "owner",
				"marco": "member",
			},
		},
	}

	clubIDs := make(map[string]int, len(clubSpecs))
	for _, c := range clubSpecs {
		cid, err := upsertClub(db, c, userIDs)
		if err != nil {
			log.Fatalf("Failed to seed club %s: %v", c.Name, err)
		}
		clubIDs[c.Name] = cid
	}
	log.Printf("Seeded %d clubs (public, private, owner & member roles)", len(clubSpecs))

	// 4. Seed Custom, Club-Only, and AI-Generated Quizzes
	customQuizzes := []seedQuizSpec{
		{
			Title:       "World Capitals Lightning Round",
			Description: "Tricky capitals that trip up even seasoned trivia pros!",
			Category:    "Geography",
			Difficulty:  "medium",
			Creator:     "selam",
			IsPublic:    true,
			Questions: []quiz.Question{
				{
					ID:          1,
					Text:        "Which city is the capital of Australia?",
					Options:     []string{"Sydney", "Canberra", "Melbourne", "Perth"},
					Correct:     1,
					Points:      10,
					Explanation: "Canberra was chosen as a compromise between rivals Sydney and Melbourne in 1908.",
				},
				{
					ID:          2,
					Text:        "What is the capital city of Canada?",
					Options:     []string{"Toronto", "Vancouver", "Ottawa", "Montreal"},
					Correct:     2,
					Points:      10,
					Explanation: "Queen Victoria selected Ottawa as Canada's capital in 1857.",
				},
				{
					ID:          3,
					Text:        "Which city serves as the capital of Brazil?",
					Options:     []string{"Rio de Janeiro", "São Paulo", "Brasília", "Salvador"},
					Correct:     2,
					Points:      10,
					Explanation: "Brasília was purpose-built and inaugurated as Brazil's capital in 1960.",
				},
				{
					ID:          4,
					Text:        "What is the capital of Turkey?",
					Options:     []string{"Istanbul", "Ankara", "Izmir", "Antalya"},
					Correct:     1,
					Points:      10,
					Explanation: "Ankara replaced Istanbul as the capital when the Republic of Turkey was founded in 1923.",
				},
				{
					ID:          5,
					Text:        "Which city is the capital of New Zealand?",
					Options:     []string{"Auckland", "Christchurch", "Wellington", "Queenstown"},
					Correct:     2,
					Points:      10,
					Explanation: "Wellington is the world's southernmost capital of a sovereign state.",
				},
			},
		},
		{
			Title:       "Late Night Movie Quotes",
			Description: "Club-exclusive movie trivia crafted for Night Owls Trivia.",
			Category:    "Movies",
			Difficulty:  "easy",
			Creator:     "selam",
			ClubName:    "Night Owls Trivia",
			IsPublic:    false,
			Questions: []quiz.Question{
				{
					ID:          1,
					Text:        "Which film features the line: 'Here's looking at you, kid'?",
					Options:     []string{"Casablanca", "Citizen Kane", "Gone with the Wind", "The Godfather"},
					Correct:     0,
					Points:      10,
					Explanation: "Humphrey Bogart says this iconic line to Ingrid Bergman in Casablanca (1942).",
				},
				{
					ID:          2,
					Text:        "In 'The Matrix', which pill does Neo take?",
					Options:     []string{"Blue pill", "Red pill", "Green pill", "Yellow pill"},
					Correct:     1,
					Points:      10,
					Explanation: "Neo swallows the red pill to wake up from the simulated reality.",
				},
				{
					ID:          3,
					Text:        "Which Pixar film popularized the phrase 'To infinity and beyond!'?",
					Options:     []string{"Finding Nemo", "The Incredibles", "Toy Story", "Monsters, Inc."},
					Correct:     2,
					Points:      10,
					Explanation: "Buzz Lightyear's signature catchphrase debuted in Toy Story (1995).",
				},
				{
					ID:          4,
					Text:        "Who says 'May the Force be with you' first in Star Wars (1977)?",
					Options:     []string{"Luke Skywalker", "General Dodonna", "Obi-Wan Kenobi", "Han Solo"},
					Correct:     1,
					Points:      10,
					Explanation: "General Jan Dodonna is actually the first character to utter the exact phrase during the Death Star briefing.",
				},
				{
					ID:          5,
					Text:        "Which 1993 blockbuster warned 'Life, uh, finds a way'?",
					Options:     []string{"Jurassic Park", "Terminator 2", "Independence Day", "Men in Black"},
					Correct:     0,
					Points:      10,
					Explanation: "Jeff Goldblum's Dr. Ian Malcolm delivers this famous quote in Jurassic Park.",
				},
			},
		},
		{
			Title:        "AI-Crafted Space Oddities",
			Description: "Mind-bending astronomy facts about moons, black holes, and missions.",
			Category:     "Science",
			Difficulty:   "hard",
			Creator:      "theo",
			IsPublic:     true,
			AIGenerated:  true,
			SourcePrompt: "Surprising facts about moons, black holes, and space exploration",
			Questions: []quiz.Question{
				{
					ID:          1,
					Text:        "Which planet in our solar system rotates on its side at roughly 98 degrees?",
					Options:     []string{"Neptune", "Saturn", "Uranus", "Venus"},
					Correct:     2,
					Points:      10,
					Explanation: "Uranus has an extreme axial tilt of about 97.8 degrees, causing extreme 42-year polar seasons.",
				},
				{
					ID:          2,
					Text:        "Which moon of Saturn has liquid methane lakes and a thick nitrogen atmosphere?",
					Options:     []string{"Enceladus", "Europa", "Titan", "Io"},
					Correct:     2,
					Points:      10,
					Explanation: "Titan is the only known moon with a dense atmosphere and stable surface liquid bodies.",
				},
				{
					ID:          3,
					Text:        "What is the boundary around a black hole beyond which nothing can escape?",
					Options:     []string{"Photon belt", "Event horizon", "Roche limit", "Kuiper edge"},
					Correct:     1,
					Points:      10,
					Explanation: "Once matter or light crosses the event horizon, escape velocity exceeds the speed of light.",
				},
				{
					ID:          4,
					Text:        "Which spacecraft became the first human-made object to enter interstellar space?",
					Options:     []string{"Pioneer 10", "Voyager 1", "New Horizons", "Cassini"},
					Correct:     1,
					Points:      10,
					Explanation: "Voyager 1 crossed the heliopause into interstellar space in August 2012.",
				},
				{
					ID:          5,
					Text:        "On which planet is a single day (sidereal rotation) longer than its year?",
					Options:     []string{"Mercury", "Mars", "Venus", "Pluto"},
					Correct:     2,
					Points:      10,
					Explanation: "Venus takes 243 Earth days to rotate once, but only 225 Earth days to orbit the Sun.",
				},
			},
		},
	}

	for _, q := range customQuizzes {
		var clubID *int
		if q.ClubName != "" {
			if cid, ok := clubIDs[q.ClubName]; ok {
				clubID = &cid
			}
		}
		if _, err := upsertQuiz(db, q, userIDs[q.Creator], clubID); err != nil {
			log.Fatalf("Failed to seed quiz %s: %v", q.Title, err)
		}
	}
	log.Printf("Seeded %d custom/club/AI quizzes", len(customQuizzes))

	// 5. Seed Completed Matches with Detailed Per-Question Answer Telemetry
	matches := []seedMatchSpec{
		{
			RoomCode:    "SEED01",
			QuizTitle:   "World Capitals Lightning Round",
			MatchType:   "1v1",
			Winner:      "selam",
			Host:        "selam",
			CompletedAt: 45 * time.Minute,
			Players: []seedMatchPlayerSpec{
				{Username: "selam", CorrectMask: []bool{true, true, true, true, true}, AvgResponseMs: 3100, EloDelta: 14},
				{Username: "theo", CorrectMask: []bool{true, true, false, true, true}, AvgResponseMs: 4200, EloDelta: -14},
			},
		},
		{
			RoomCode:    "SEED02",
			QuizTitle:   "General Knowledge Basics",
			MatchType:   "party",
			Winner:      "selam",
			Host:        "selam",
			CompletedAt: 3 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "selam", CorrectMask: []bool{true, true, true, true, true}, AvgResponseMs: 2800, EloDelta: 16},
				{Username: "theo", CorrectMask: []bool{true, true, true, false, true}, AvgResponseMs: 3500, EloDelta: 4},
				{Username: "priya", CorrectMask: []bool{true, true, false, true, true}, AvgResponseMs: 4900, EloDelta: -6},
				{Username: "marco", CorrectMask: []bool{true, false, true, false, true}, AvgResponseMs: 6100, EloDelta: -14},
			},
		},
		{
			RoomCode:    "SEED03",
			QuizTitle:   "Tech Trivia",
			MatchType:   "1v1",
			Winner:      "theo",
			Host:        "theo",
			CompletedAt: 8 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "theo", CorrectMask: []bool{true, true, true, true, true}, AvgResponseMs: 3400, EloDelta: 18},
				{Username: "selam", CorrectMask: []bool{true, false, true, true, false}, AvgResponseMs: 5300, EloDelta: -18},
			},
		},
		{
			RoomCode:    "SEED04",
			QuizTitle:   "Science Fundamentals",
			MatchType:   "1v1",
			Winner:      "selam",
			Host:        "selam",
			CompletedAt: 20 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "selam", CorrectMask: []bool{true, true, true, false, true}, AvgResponseMs: 3700, EloDelta: 11},
				{Username: "priya", CorrectMask: []bool{true, false, true, true, false}, AvgResponseMs: 4800, EloDelta: -11},
			},
		},
		{
			RoomCode:    "SEED05",
			QuizTitle:   "World History Challenge",
			MatchType:   "solo",
			Winner:      "selam",
			Host:        "selam",
			CompletedAt: 28 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "selam", CorrectMask: []bool{true, true, false, true, true}, AvgResponseMs: 4100, EloDelta: 0},
			},
		},
		{
			RoomCode:    "SEED06",
			QuizTitle:   "Cinema Classics",
			MatchType:   "1v1",
			Winner:      "priya",
			Host:        "priya",
			CompletedAt: 36 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "priya", CorrectMask: []bool{true, true, true, true, false}, AvgResponseMs: 3900, EloDelta: 15},
				{Username: "marco", CorrectMask: []bool{true, false, true, false, true}, AvgResponseMs: 5600, EloDelta: -15},
			},
		},
		{
			RoomCode:    "SEED07",
			QuizTitle:   "AI-Crafted Space Oddities",
			MatchType:   "1v1",
			Winner:      "devon",
			Host:        "devon",
			CompletedAt: 48 * time.Hour,
			Players: []seedMatchPlayerSpec{
				{Username: "devon", CorrectMask: []bool{true, true, true, false, true}, AvgResponseMs: 4500, EloDelta: 16},
				{Username: "zara", CorrectMask: []bool{true, false, true, true, false}, AvgResponseMs: 6200, EloDelta: -16},
			},
		},
	}

	seededMatches := 0
	for _, m := range matches {
		created, err := ensureMatch(db, m, userIDs)
		if err != nil {
			log.Fatalf("Failed to seed match %s: %v", m.RoomCode, err)
		}
		if created {
			seededMatches++
		}
	}
	log.Printf("Seeded %d new completed matches (%d total defined)", seededMatches, len(matches))

	// 6. Clear Redis leaderboard caches so live server immediately serves fresh data
	if rdb != nil {
		ctx := context.Background()
		keys, err := rdb.Keys(ctx, "leaderboard:*").Result()
		if err == nil && len(keys) > 0 {
			if err := rdb.Del(ctx, keys...).Err(); err == nil {
				log.Printf("Cleared %d Redis leaderboard cache keys", len(keys))
			}
		}
	}

	fmt.Println("\n=== hubbub Seed Complete ===")
	fmt.Printf("Password for all accounts: %s\n", demoPassword)
	fmt.Println("Accounts:")
	for _, u := range users {
		fmt.Printf("  - %-6s | %-18s | Lv %-2d | %4d XP | ELO %4d (%s)\n",
			u.Username, u.Email, u.Level, u.TotalXP, u.EloRating, game.EloTier(u.EloRating))
	}
	fmt.Println("Club Invite Codes: OWLS2026 (public), BUZZ4FUN (public), SPACE101 (public), TRIVIA99 (private)")
}

func resetDemoData(db *sql.DB, users []seedUserSpec) error {
	// Remove seeded matches by room_code prefix
	if _, err := db.Exec(`DELETE FROM matches WHERE room_code LIKE 'SEED%'`); err != nil {
		return err
	}
	// Remove seeded custom quizzes
	if _, err := db.Exec(`DELETE FROM quizzes WHERE title IN ('World Capitals Lightning Round', 'Late Night Movie Quotes', 'AI-Crafted Space Oddities')`); err != nil {
		return err
	}
	// Remove seeded clubs
	if _, err := db.Exec(`DELETE FROM clubs WHERE invite_code IN ('OWLS2026', 'BUZZ4FUN', 'SPACE101', 'TRIVIA99')`); err != nil {
		return err
	}
	// Remove seeded users (cascades to friends, streaks, achievements, leaderboards, etc.)
	for _, u := range users {
		if _, err := db.Exec(`DELETE FROM users WHERE email = $1 OR username = $2`, u.Email, u.Username); err != nil {
			return err
		}
	}
	return nil
}

func getActiveSeason(db *sql.DB) string {
	var name string
	if err := db.QueryRow(`SELECT name FROM seasons WHERE is_active = true ORDER BY starts_at DESC LIMIT 1`).Scan(&name); err == nil && name != "" {
		return name
	}
	return "Season 1"
}

func upsertUser(db *sql.DB, u seedUserSpec, passwordHash string) (int, error) {
	var id int
	err := db.QueryRow(`
		INSERT INTO users (username, email, password_hash, avatar, xp, total_xp, level, rank, elo_rating, is_admin, total_correct_answers)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (email) DO UPDATE SET
			username = EXCLUDED.username,
			password_hash = EXCLUDED.password_hash,
			avatar = EXCLUDED.avatar,
			xp = EXCLUDED.xp,
			total_xp = EXCLUDED.total_xp,
			level = EXCLUDED.level,
			rank = EXCLUDED.rank,
			elo_rating = EXCLUDED.elo_rating,
			is_admin = EXCLUDED.is_admin,
			total_correct_answers = EXCLUDED.total_correct_answers,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, u.Username, u.Email, passwordHash, u.Avatar, u.XP, u.TotalXP, u.Level, u.Rank, u.EloRating, u.IsAdmin, u.TotalCorrectAnswers).Scan(&id)
	return id, err
}

func upsertStreak(db *sql.DB, userID int, u seedUserSpec) error {
	var lastLogin interface{}
	if u.DailyLoginStreak > 0 {
		lastLogin = time.Now().Format("2006-01-02")
	}
	_, err := db.Exec(`
		INSERT INTO streaks (user_id, current_win_streak, longest_win_streak, daily_login_streak, last_login, updated_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO UPDATE SET
			current_win_streak = EXCLUDED.current_win_streak,
			longest_win_streak = EXCLUDED.longest_win_streak,
			daily_login_streak = EXCLUDED.daily_login_streak,
			last_login = EXCLUDED.last_login,
			updated_at = CURRENT_TIMESTAMP
	`, userID, u.CurrentWinStreak, u.LongestWinStreak, u.DailyLoginStreak, lastLogin)
	return err
}

func seedUserAchievements(db *sql.DB, userID int, names []string) error {
	for _, name := range names {
		_, err := db.Exec(`
			INSERT INTO user_achievements (user_id, achievement_id)
			SELECT $1, id FROM achievements WHERE name = $2
			ON CONFLICT (user_id, achievement_id) DO NOTHING
		`, userID, name)
		if err != nil {
			return err
		}
	}
	return nil
}

func upsertSeasonalScore(db *sql.DB, userID int, season string, score int) error {
	_, err := db.Exec(`
		INSERT INTO leaderboards (user_id, leaderboard_type, season, score, updated_at)
		VALUES ($1, 'seasonal', $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id, leaderboard_type, season) DO UPDATE SET
			score = EXCLUDED.score,
			updated_at = CURRENT_TIMESTAMP
	`, userID, season, score)
	return err
}

func upsertFriendship(db *sql.DB, userID, friendID int, status string) error {
	var existingID int
	err := db.QueryRow(`
		SELECT id FROM friends
		WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)
		LIMIT 1
	`, userID, friendID).Scan(&existingID)
	if err == nil {
		_, err = db.Exec(`UPDATE friends SET user_id = $1, friend_id = $2, status = $3 WHERE id = $4`, userID, friendID, status, existingID)
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = db.Exec(`INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, $3)`, userID, friendID, status)
	return err
}

func upsertClub(db *sql.DB, c seedClubSpec, userIDs map[string]int) (int, error) {
	ownerID := userIDs[c.Owner]
	var clubID int
	err := db.QueryRow(`SELECT id FROM clubs WHERE invite_code = $1 LIMIT 1`, c.InviteCode).Scan(&clubID)
	if err == sql.ErrNoRows {
		err = db.QueryRow(`
			INSERT INTO clubs (name, description, owner_id, avatar, visibility, invite_code)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, c.Name, c.Description, ownerID, c.Avatar, c.Visibility, c.InviteCode).Scan(&clubID)
		if err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	} else {
		_, err = db.Exec(`
			UPDATE clubs SET name = $1, description = $2, owner_id = $3, avatar = $4, visibility = $5
			WHERE id = $6
		`, c.Name, c.Description, ownerID, c.Avatar, c.Visibility, clubID)
		if err != nil {
			return 0, err
		}
	}

	for username, role := range c.Members {
		uid := userIDs[username]
		_, err = db.Exec(`
			INSERT INTO club_members (club_id, user_id, role)
			VALUES ($1, $2, $3)
			ON CONFLICT (club_id, user_id) DO UPDATE SET role = EXCLUDED.role
		`, clubID, uid, role)
		if err != nil {
			return 0, err
		}
	}
	return clubID, nil
}

func upsertQuiz(db *sql.DB, q seedQuizSpec, creatorID int, clubID *int) (int, error) {
	qJSON, err := json.Marshal(q.Questions)
	if err != nil {
		return 0, err
	}

	var quizID int
	err = db.QueryRow(`SELECT id FROM quizzes WHERE title = $1 AND creator_id = $2 LIMIT 1`, q.Title, creatorID).Scan(&quizID)
	if err == sql.ErrNoRows {
		err = db.QueryRow(`
			INSERT INTO quizzes (title, description, category, difficulty, creator_id, club_id, questions, is_public, ai_generated, source_prompt)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`, q.Title, q.Description, q.Category, q.Difficulty, creatorID, clubID, qJSON, q.IsPublic, q.AIGenerated, q.SourcePrompt).Scan(&quizID)
		return quizID, err
	}
	if err != nil {
		return 0, err
	}

	_, err = db.Exec(`
		UPDATE quizzes
		SET description = $1, category = $2, difficulty = $3, club_id = $4, questions = $5,
		    is_public = $6, ai_generated = $7, source_prompt = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
	`, q.Description, q.Category, q.Difficulty, clubID, qJSON, q.IsPublic, q.AIGenerated, q.SourcePrompt, quizID)
	return quizID, err
}

func ensureMatch(db *sql.DB, m seedMatchSpec, userIDs map[string]int) (bool, error) {
	var existingID int
	err := db.QueryRow(`SELECT id FROM matches WHERE room_code = $1 LIMIT 1`, m.RoomCode).Scan(&existingID)
	if err == nil {
		return false, nil // already seeded
	}
	if err != sql.ErrNoRows {
		return false, err
	}

	var quizID int
	var questionsRaw []byte
	if err := db.QueryRow(`SELECT id, questions FROM quizzes WHERE title = $1 LIMIT 1`, m.QuizTitle).Scan(&quizID, &questionsRaw); err != nil {
		return false, fmt.Errorf("quiz %q not found: %w", m.QuizTitle, err)
	}

	var questions []quiz.Question
	if err := json.Unmarshal(questionsRaw, &questions); err != nil {
		return false, err
	}

	completedAt := time.Now().Add(-m.CompletedAt)
	createdAt := completedAt.Add(-2 * time.Minute)
	var winnerID *int
	if m.Winner != "" {
		wid := userIDs[m.Winner]
		winnerID = &wid
	}
	var hostID *int
	if m.Host != "" {
		hid := userIDs[m.Host]
		hostID = &hid
	}

	var matchID int
	err = db.QueryRow(`
		INSERT INTO matches (quiz_id, match_type, status, winner_id, host_id, room_code, created_at, completed_at)
		VALUES ($1, $2, 'completed', $3, $4, $5, $6, $7)
		RETURNING id
	`, quizID, m.MatchType, winnerID, hostID, m.RoomCode, createdAt, completedAt).Scan(&matchID)
	if err != nil {
		return false, err
	}

	for _, p := range m.Players {
		records := make([]game.AnswerRecord, 0, len(questions))
		totalScore := 0
		for i, q := range questions {
			isCorrect := i < len(p.CorrectMask) && p.CorrectMask[i]
			selected := q.Correct
			if !isCorrect {
				selected = (q.Correct + 1) % len(q.Options)
			}
			// Vary per-question speed slightly around AvgResponseMs
			timeMs := p.AvgResponseMs + ((i%3)-1)*450
			if timeMs < 900 {
				timeMs = 900
			}
			pts := 0
			if isCorrect {
				speedBonus := (15000 - timeMs) / 150
				if speedBonus < 0 {
					speedBonus = 0
				}
				pts = 100 + speedBonus
				totalScore += pts
			}
			records = append(records, game.AnswerRecord{
				QuestionIndex: i,
				Selected:      selected,
				Correct:       isCorrect,
				TimeMs:        timeMs,
				Points:        pts,
			})
		}

		answersJSON, err := json.Marshal(records)
		if err != nil {
			return false, err
		}

		_, err = db.Exec(`
			INSERT INTO match_players (match_id, user_id, score, answers, elo_delta)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (match_id, user_id) DO UPDATE SET
				score = EXCLUDED.score,
				answers = EXCLUDED.answers,
				elo_delta = EXCLUDED.elo_delta
		`, matchID, userIDs[p.Username], totalScore, answersJSON, p.EloDelta)
		if err != nil {
			return false, err
		}
	}

	return true, nil
}
