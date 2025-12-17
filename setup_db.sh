#!/bin/bash

echo "🎯 QuizMaster - Database Setup Script"
echo "======================================"
echo ""

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install it first."
    exit 1
fi

echo "📦 Creating database..."
createdb quizapp 2>/dev/null || echo "⚠️  Database 'quizapp' already exists"

echo "🔧 Running migrations..."
psql -d quizapp -f migrations/001_init.sql

if [ $? -eq 0 ]; then
    echo "✅ Database setup completed successfully!"
    echo ""
    echo "📊 Database: quizapp"
    echo "🔗 Connection: postgresql://postgres@localhost:5432/quizapp"
else
    echo "❌ Migration failed. Please check the error messages above."
    exit 1
fi
