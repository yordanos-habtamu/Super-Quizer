#!/bin/bash
set -e

echo "🎯 QuizMaster - Database Setup Script"
echo "======================================"
echo ""

if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install it first."
    exit 1
fi

DB_NAME="${DB_NAME:-quizapp}"

echo "📦 Creating database '$DB_NAME'..."
createdb "$DB_NAME" 2>/dev/null || echo "⚠️  Database '$DB_NAME' already exists"

echo "🔧 Running schema initialization (001_init.sql)..."
psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/001_init.sql

echo "🔧 Running stabilization migration (004_stabilization.sql)..."
psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/004_stabilization.sql

echo "🔧 Running MVP parity migration (005_mvp_parity.sql)..."
psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/005_mvp_parity.sql

echo "🔧 Running gameplay & LLM migration (006_gameplay_and_llm.sql)..."
psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/006_gameplay_and_llm.sql

echo "🔧 Running competitive & analytics migration (007_competitive_and_analytics.sql)..."
psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/007_competitive_and_analytics.sql

QUIZ_COUNT=$(psql -tAc "SELECT COUNT(*) FROM quizzes;" -d "$DB_NAME")
if [ "$QUIZ_COUNT" = "0" ]; then
    echo "🌱 Seeding default quizzes (002_seed_quizzes.sql)..."
    psql -v ON_ERROR_STOP=1 -d "$DB_NAME" -f migrations/002_seed_quizzes.sql
else
    echo "ℹ️  Skipping quiz seed ($QUIZ_COUNT quizzes already exist)"
fi

echo "✅ Database setup completed successfully!"
echo ""
echo "📊 Database: $DB_NAME"
echo "🔗 Connection: postgresql://postgres@localhost:5432/$DB_NAME"
