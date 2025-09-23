#!/bin/bash

# Pago Environment Setup Script
# This script helps you set up your environment configuration

set -e

echo "🚀 Setting up Pago environment configuration..."

# Check if .env already exists
if [ -f ".env" ]; then
    echo "⚠️  .env file already exists. Do you want to overwrite it? (y/N)"
    read -r response
    if [[ ! "$response" =~ ^[Yy]$ ]]; then
        echo "❌ Setup cancelled."
        exit 0
    fi
fi

# Copy the example environment file
if [ -f "env.example" ]; then
    cp env.example .env
    echo "✅ Created .env file from env.example"
else
    echo "❌ env.example file not found. Please make sure you're in the project root directory."
    exit 1
fi

echo ""
echo "📝 Please edit .env file with your database configuration:"
echo "   - DB_HOST: Your PostgreSQL host (default: localhost)"
echo "   - DB_PORT: Your PostgreSQL port (default: 5432)"
echo "   - DB_USER: Your database username (default: postgres)"
echo "   - DB_PASSWORD: Your database password (default: password)"
echo "   - DB_NAME: Your database name (default: postgres)"
echo "   - DB_SSLMODE: SSL mode (default: disable)"
echo "   - PORT: Server port (default: 8080)"
echo ""

# Check if user wants to edit the file
echo "Would you like to edit the .env file now? (y/N)"
read -r response
if [[ "$response" =~ ^[Yy]$ ]]; then
    if command -v nano &> /dev/null; then
        nano .env
    elif command -v vim &> /dev/null; then
        vim .env
    elif command -v code &> /dev/null; then
        code .env
    else
        echo "Please edit .env file with your preferred editor."
    fi
fi

echo ""
echo "🎉 Environment setup complete!"
echo ""
echo "Next steps:"
echo "1. Make sure your PostgreSQL database is running"
echo "2. Update the database configuration in .env if needed"
echo "3. Run the application:"
echo "   go run cmd/example/main.go"
echo ""
echo "For more information, see ENVIRONMENT.md"
