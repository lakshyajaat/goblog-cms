#!/bin/bash

# Blog CMS Quick Setup Script
# This script helps you quickly set up the database and verify the application

set -e

echo "🚀 GoBlog CMS Quick Setup"
echo "========================="
echo ""

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    exit 1
fi

# Check if Redis is installed
if ! command -v redis-cli &> /dev/null; then
    echo "⚠️  Redis is not installed. Caching will not work."
    echo "   Install Redis with: brew install redis (macOS)"
else
    # Check if Redis is running
    if ! redis-cli ping &> /dev/null; then
        echo "⚠️  Redis is not running. Starting Redis..."
        redis-server --daemonize yes || echo "Failed to start Redis"
    else
        echo "✅ Redis is running"
    fi
fi

echo ""
echo "Setting up database..."

# Create database
echo "Creating database 'goblog'..."
psql -U postgres -c "DROP DATABASE IF EXISTS goblog;" 2>/dev/null || true
psql -U postgres -c "CREATE DATABASE goblog;" || {
    echo "❌ Failed to create database. Make sure PostgreSQL is running and you have the correct credentials."
    exit 1
}

echo "✅ Database created"

# Run migrations
echo "Running migrations..."
psql -U postgres -d goblog -f migrations/001_initial.sql || {
    echo "❌ Failed to run migrations"
    exit 1
}

echo "✅ Migrations completed"

# Load sample data
echo "Loading sample data..."
psql -U postgres -d goblog -f migrations/sample_data.sql || {
    echo "❌ Failed to load sample data"
    exit 1
}

echo "✅ Sample data loaded"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✨ Setup Complete!"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "Next steps:"
echo "  1. Start the server:"
echo "     go run cmd/server/main.go"
echo "     (or 'make run')"
echo ""
echo "  2. Open your browser:"
echo "     Public site:  http://localhost:8080"
echo "     Admin panel:  http://localhost:8080/admin/login"
echo ""
echo "  3. Login credentials:"
echo "     Username: admin"
echo "     Password: admin123"
echo ""
echo "  4. Health check:"
echo "     http://localhost:8080/health"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
