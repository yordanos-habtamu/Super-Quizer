-- Add demo match data for testing dashboard stats
-- This creates matches for users 1 and 2 with some wins/losses

-- Add matches (user 1 wins 2 out of 3)
INSERT INTO matches (quiz_id, match_type, status, winner_id, completed_at)
VALUES 
  (17, '1v1', 'completed', 1, NOW() - INTERVAL '1 day'),
  (15, '1v1', 'completed', 2, NOW() - INTERVAL '2 hours'),
  (17, '1v1', 'completed', 1, NOW() - INTERVAL '30 minutes')
RETURNING id;

-- Note: Get the match IDs from above and use them below
-- Or run this to get the last 3 match IDs:
DO $$
DECLARE
  match_id_1 INT;
  match_id_2 INT;
  match_id_3 INT;
BEGIN
  SELECT id INTO match_id_1 FROM matches WHERE quiz_id = 17 ORDER BY created_at DESC LIMIT 1 OFFSET 2;
  SELECT id INTO match_id_2 FROM matches WHERE quiz_id = 15 ORDER BY created_at DESC LIMIT 1 OFFSET 1;
  SELECT id INTO match_id_3 FROM matches WHERE quiz_id = 17 ORDER BY created_at DESC LIMIT 1;
  
  -- Add match players for user 1 (2 wins, 1 loss)
  INSERT INTO match_players (match_id, user_id, score, answers)
  VALUES 
    (match_id_1, 1, 450, '[]'),
    (match_id_1, 2, 320, '[]'),
    (match_id_2, 1, 280, '[]'),
    (match_id_2, 2, 510, '[]'),
    (match_id_3, 1, 600, '[]'),
    (match_id_3, 2, 400, '[]');
    
  RAISE NOTICE 'Added 3 matches with players for users 1 and 2';
END $$;

-- Update streaks for user 1
INSERT INTO streaks (user_id, current_win_streak, longest_win_streak)
VALUES (1, 2, 3)
ON CONFLICT (user_id) DO UPDATE 
SET current_win_streak = 2, longest_win_streak = GREATEST(streaks.longest_win_streak, 3);

-- Update streaks for user 2
INSERT INTO streaks (user_id, current_win_streak, longest_win_streak)
VALUES (2, 1, 2)
ON CONFLICT (user_id) DO UPDATE 
SET current_win_streak = 1, longest_win_streak = GREATEST(streaks.longest_win_streak, 2);

-- Verify the data
SELECT 'User 1 Stats:' as label, 
       COUNT(*) as total_matches,
       SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END) as wins,
       SUM(CASE WHEN mp.user_id != m.winner_id THEN 1 ELSE 0 END) as losses
FROM match_players mp
JOIN matches m ON mp.match_id = m.id
WHERE mp.user_id = 1;

SELECT 'User 2 Stats:' as label,
       COUNT(*) as total_matches,
       SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END) as wins,
       SUM(CASE WHEN mp.user_id != m.winner_id THEN 1 ELSE 0 END) as losses
FROM match_players mp
JOIN matches m ON mp.match_id = m.id
WHERE mp.user_id = 2;
