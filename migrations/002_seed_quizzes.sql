-- Quiz Seeder - Sample Quizzes for Testing
-- Run this with: psql -U creed47 -d quizapp -f migrations/002_seed_quizzes.sql

-- General Knowledge Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'General Knowledge Basics',
  'Test your general knowledge with these fundamental questions',
  'General Knowledge',
  'easy',
  NULL,
  '[
    {"id": 1, "text": "What is the capital of France?", "options": ["London", "Paris", "Berlin", "Madrid"], "correct": 1, "points": 10},
    {"id": 2, "text": "How many continents are there?", "options": ["5", "6", "7", "8"], "correct": 2, "points": 10},
    {"id": 3, "text": "What is the largest ocean?", "options": ["Atlantic", "Indian", "Arctic", "Pacific"], "correct": 3, "points": 10},
    {"id": 4, "text": "What year did World War II end?", "options": ["1943", "1944", "1945", "1946"], "correct": 2, "points": 10},
    {"id": 5, "text": "What is the chemical symbol for water?", "options": ["H2O", "CO2", "O2", "N2"], "correct": 0, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- History Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'World History Challenge',
  'Journey through important historical events',
  'History',
  'medium',
  NULL,
  '[
    {"id": 1, "text": "Who was the first President of the United States?", "options": ["Thomas Jefferson", "George Washington", "John Adams", "Benjamin Franklin"], "correct": 1, "points": 10},
    {"id": 2, "text": "In which year did the Berlin Wall fall?", "options": ["1987", "1988", "1989", "1990"], "correct": 2, "points": 10},
    {"id": 3, "text": "Who discovered America?", "options": ["Christopher Columbus", "Leif Erikson", "Amerigo Vespucci", "Marco Polo"], "correct": 0, "points": 10},
    {"id": 4, "text": "What ancient wonder was located in Egypt?", "options": ["Hanging Gardens", "Colossus of Rhodes", "Great Pyramid", "Lighthouse"], "correct": 2, "points": 10},
    {"id": 5, "text": "Who was known as the Iron Lady?", "options": ["Angela Merkel", "Margaret Thatcher", "Golda Meir", "Indira Gandhi"], "correct": 1, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Geography Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Geography Master',
  'Explore the world through geography',
  'Geography',
  'medium',
  NULL,
  '[
    {"id": 1, "text": "What is the longest river in the world?", "options": ["Amazon", "Nile", "Yangtze", "Mississippi"], "correct": 1, "points": 10},
    {"id": 2, "text": "Which country has the most population?", "options": ["India", "USA", "China", "Indonesia"], "correct": 2, "points": 10},
    {"id": 3, "text": "What is the smallest country in the world?", "options": ["Monaco", "Vatican City", "San Marino", "Liechtenstein"], "correct": 1, "points": 10},
    {"id": 4, "text": "Mount Everest is located in which mountain range?", "options": ["Alps", "Andes", "Rockies", "Himalayas"], "correct": 3, "points": 10},
    {"id": 5, "text": "What is the capital of Australia?", "options": ["Sydney", "Melbourne", "Canberra", "Brisbane"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Science Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Science Fundamentals',
  'Test your knowledge of basic science',
  'Science',
  'easy',
  NULL,
  '[
    {"id": 1, "text": "What is the center of an atom called?", "options": ["Electron", "Proton", "Nucleus", "Neutron"], "correct": 2, "points": 10},
    {"id": 2, "text": "What gas do plants absorb from the atmosphere?", "options": ["Oxygen", "Nitrogen", "Carbon Dioxide", "Hydrogen"], "correct": 2, "points": 10},
    {"id": 3, "text": "How many planets are in our solar system?", "options": ["7", "8", "9", "10"], "correct": 1, "points": 10},
    {"id": 4, "text": "What is the speed of light?", "options": ["300,000 km/s", "150,000 km/s", "450,000 km/s", "600,000 km/s"], "correct": 0, "points": 10},
    {"id": 5, "text": "What is the hardest natural substance?", "options": ["Gold", "Iron", "Diamond", "Platinum"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Mathematics Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Math Quick Fire',
  'Speed through these math problems',
  'Mathematics',
  'easy',
  NULL,
  '[
    {"id": 1, "text": "What is 15 + 27?", "options": ["40", "41", "42", "43"], "correct": 2, "points": 10},
    {"id": 2, "text": "What is 12 × 8?", "options": ["84", "92", "96", "104"], "correct": 2, "points": 10},
    {"id": 3, "text": "What is the square root of 64?", "options": ["6", "7", "8", "9"], "correct": 2, "points": 10},
    {"id": 4, "text": "What is 100 ÷ 4?", "options": ["20", "25", "30", "35"], "correct": 1, "points": 10},
    {"id": 5, "text": "What is the value of π (pi) approximately?", "options": ["2.14", "3.14", "4.14", "5.14"], "correct": 1, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Technology Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Tech Trivia',
  'How well do you know technology?',
  'Technology',
  'medium',
  NULL,
  '[
    {"id": 1, "text": "Who founded Microsoft?", "options": ["Steve Jobs", "Bill Gates", "Mark Zuckerberg", "Elon Musk"], "correct": 1, "points": 10},
    {"id": 2, "text": "What does CPU stand for?", "options": ["Central Processing Unit", "Computer Personal Unit", "Central Processor Utility", "Core Processing Unit"], "correct": 0, "points": 10},
    {"id": 3, "text": "What year was the iPhone first released?", "options": ["2005", "2006", "2007", "2008"], "correct": 2, "points": 10},
    {"id": 4, "text": "What does HTML stand for?", "options": ["Hyper Text Markup Language", "High Tech Modern Language", "Home Tool Markup Language", "Hyperlinks Text Mode Language"], "correct": 0, "points": 10},
    {"id": 5, "text": "Which company developed the Android operating system?", "options": ["Apple", "Microsoft", "Google", "Samsung"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Sports Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Sports Champions',
  'Test your sports knowledge',
  'Sports',
  'easy',
  NULL,
  '[
    {"id": 1, "text": "How many players are on a soccer team?", "options": ["9", "10", "11", "12"], "correct": 2, "points": 10},
    {"id": 2, "text": "What sport is played at Wimbledon?", "options": ["Golf", "Tennis", "Cricket", "Rugby"], "correct": 1, "points": 10},
    {"id": 3, "text": "How many rings are on the Olympic flag?", "options": ["4", "5", "6", "7"], "correct": 1, "points": 10},
    {"id": 4, "text": "In which sport would you perform a slam dunk?", "options": ["Volleyball", "Basketball", "Tennis", "Badminton"], "correct": 1, "points": 10},
    {"id": 5, "text": "What color is the center of an archery target?", "options": ["Red", "Blue", "Yellow", "Black"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Movies Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Cinema Classics',
  'Test your movie knowledge',
  'Movies',
  'medium',
  NULL,
  '[
    {"id": 1, "text": "Who directed Titanic?", "options": ["Steven Spielberg", "James Cameron", "Christopher Nolan", "Martin Scorsese"], "correct": 1, "points": 10},
    {"id": 2, "text": "What is the highest-grossing film of all time?", "options": ["Avatar", "Avengers: Endgame", "Titanic", "Star Wars"], "correct": 0, "points": 10},
    {"id": 3, "text": "Who played Iron Man in the Marvel movies?", "options": ["Chris Evans", "Chris Hemsworth", "Robert Downey Jr.", "Mark Ruffalo"], "correct": 2, "points": 10},
    {"id": 4, "text": "What year was the first Harry Potter movie released?", "options": ["1999", "2000", "2001", "2002"], "correct": 2, "points": 10},
    {"id": 5, "text": "Which movie won the Best Picture Oscar in 2020?", "options": ["1917", "Joker", "Parasite", "Once Upon a Time in Hollywood"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Music Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Music Legends',
  'How well do you know music?',
  'Music',
  'medium',
  NULL,
  '[
    {"id": 1, "text": "Who is known as the King of Pop?", "options": ["Elvis Presley", "Michael Jackson", "Prince", "Freddie Mercury"], "correct": 1, "points": 10},
    {"id": 2, "text": "Which band sang Bohemian Rhapsody?", "options": ["The Beatles", "Led Zeppelin", "Queen", "Pink Floyd"], "correct": 2, "points": 10},
    {"id": 3, "text": "How many strings does a standard guitar have?", "options": ["4", "5", "6", "7"], "correct": 2, "points": 10},
    {"id": 4, "text": "Who sang Rolling in the Deep?", "options": ["Adele", "Beyoncé", "Taylor Swift", "Rihanna"], "correct": 0, "points": 10},
    {"id": 5, "text": "What instrument does a drummer play?", "options": ["Piano", "Guitar", "Drums", "Violin"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Literature Quiz
INSERT INTO quizzes (title, description, category, difficulty, creator_id, questions, created_at)
VALUES (
  'Literary Masters',
  'Test your knowledge of classic literature',
  'Literature',
  'hard',
  NULL,
  '[
    {"id": 1, "text": "Who wrote Romeo and Juliet?", "options": ["Charles Dickens", "William Shakespeare", "Jane Austen", "Mark Twain"], "correct": 1, "points": 10},
    {"id": 2, "text": "What is the first book in the Harry Potter series?", "options": ["Chamber of Secrets", "Prisoner of Azkaban", "Philosophers Stone", "Goblet of Fire"], "correct": 2, "points": 10},
    {"id": 3, "text": "Who wrote 1984?", "options": ["Aldous Huxley", "George Orwell", "Ray Bradbury", "H.G. Wells"], "correct": 1, "points": 10},
    {"id": 4, "text": "In which novel would you find the character Atticus Finch?", "options": ["The Great Gatsby", "To Kill a Mockingbird", "Moby Dick", "Of Mice and Men"], "correct": 1, "points": 10},
    {"id": 5, "text": "Who wrote Pride and Prejudice?", "options": ["Emily Brontë", "Charlotte Brontë", "Jane Austen", "Mary Shelley"], "correct": 2, "points": 10}
  ]'::jsonb,
  CURRENT_TIMESTAMP
);

-- Display success message
SELECT 'Successfully seeded 10 quizzes across different categories!' as status;
