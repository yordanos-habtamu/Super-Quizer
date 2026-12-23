-- Add demo match data for testing dashboard stats
-- Requires at least 2 users and 2 seeded quizzes to exist

DO $$
DECLARE
  user_1_id INT;
  user_2_id INT;
  quiz_1_id INT;
  quiz_2_id INT;
  match_id_1 INT;
  match_id_2 INT;
  match_id_3 INT;
BEGIN
  SELECT id INTO user_1_id FROM users ORDER BY id ASC LIMIT 1;
  SELECT id INTO user_2_id FROM users ORDER BY id ASC LIMIT 1 OFFSET 1;
  SELECT id INTO quiz_1_id FROM quizzes ORDER BY id ASC LIMIT 1;
  SELECT id INTO quiz_2_id FROM quizzes ORDER BY id ASC LIMIT 1 OFFSET 1;

  IF user_1_id IS NULL OR user_2_id IS NULL THEN
    RAISE EXCEPTION 'At least 2 users must exist before running 003_demo_stats.sql';
  END IF;

  IF quiz_1_id IS NULL THEN
    RAISE EXCEPTION 'At least 1 quiz must exist before running 003_demo_stats.sql';
  END IF;

  IF quiz_2_id IS NULL THEN
    quiz_2_id := quiz_1_id;
  END IF;

  INSERT INTO matches (quiz_id, match_type, status, winner_id, completed_at)
  VALUES (quiz_1_id, '1v1', 'completed', user_1_id, NOW() - INTERVAL '1 day')
  RETURNING id INTO match_id_1;

  INSERT INTO matches (quiz_id, match_type, status, winner_id, completed_at)
  VALUES (quiz_2_id, '1v1', 'completed', user_2_id, NOW() - INTERVAL '2 hours')
  RETURNING id INTO match_id_2;

  INSERT INTO matches (quiz_id, match_type, status, winner_id, completed_at)
  VALUES (quiz_1_id, '1v1', 'completed', user_1_id, NOW() - INTERVAL '30 minutes')
  RETURNING id INTO match_id_3;

  INSERT INTO match_players (match_id, user_id, score, answers)
  VALUES
    (match_id_1, user_1_id, 450, '[]'),
    (match_id_1, user_2_id, 320, '[]'),
    (match_id_2, user_1_id, 280, '[]'),
    (match_id_2, user_2_id, 510, '[]'),
    (match_id_3, user_1_id, 600, '[]'),
    (match_id_3, user_2_id, 400, '[]');

  INSERT INTO streaks (user_id, current_win_streak, longest_win_streak)
  VALUES (user_1_id, 2, 3)
  ON CONFLICT (user_id) DO UPDATE
  SET current_win_streak = 2, longest_win_streak = GREATEST(streaks.longest_win_streak, 3);

  INSERT INTO streaks (user_id, current_win_streak, longest_win_streak)
  VALUES (user_2_id, 1, 2)
  ON CONFLICT (user_id) DO UPDATE
  SET current_win_streak = 1, longest_win_streak = GREATEST(streaks.longest_win_streak, 2);

  RAISE NOTICE 'Added 3 demo matches for users % and % using quizzes % and %',
    user_1_id, user_2_id, quiz_1_id, quiz_2_id;
END $$;
