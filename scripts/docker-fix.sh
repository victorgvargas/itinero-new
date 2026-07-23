#!/bin/bash

echo "🐳 Docker Permission Fix"
echo "========================"
echo ""

# Check if user is in docker group
if groups $USER | grep -q '\bdocker\b'; then
    echo "✓ User $USER is already in docker group"
else
    echo "⚠️  User $USER is NOT in docker group"
    echo ""
    echo "To add your user to the docker group, run:"
    echo "  sudo usermod -aG docker $USER"
    echo ""
    echo "Then log out and log back in, or run:"
    echo "  newgrp docker"
    echo ""
fi

echo "Checking Docker installation..."
if ! command -v docker &> /dev/null; then
    echo "✗ Docker is not installed"
    echo "  Install with: sudo apt install docker.io"
    exit 1
fi
echo "✓ Docker installed: $(docker --version)"

echo ""
echo "Checking Docker Compose..."
if ! command -v docker-compose &> /dev/null; then
    echo "✗ Docker Compose is not installed"
    echo "  Install with: sudo apt install docker-compose"
    exit 1
fi
echo "✓ Docker Compose: $(docker-compose --version)"

echo ""
echo "Checking Docker daemon..."
if docker ps &> /dev/null; then
    echo "✓ Docker daemon is running and accessible"
else
    echo "✗ Cannot connect to Docker daemon"
    echo "  Try: sudo systemctl start docker"
    exit 1
fi

echo ""
echo "✅ Docker is ready!"
echo ""
echo "You can now run:"
echo "  docker-compose up -d"
