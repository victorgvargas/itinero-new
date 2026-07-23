#!/bin/bash

echo "🔍 Itinero Verification Script"
echo "================================"

# Check Docker
echo ""
echo "📦 Checking Docker..."
if command -v docker &> /dev/null; then
    echo "✓ Docker installed: $(docker --version)"
else
    echo "✗ Docker not found. Install from https://docker.com"
    exit 1
fi

# Check Docker Compose
echo ""
echo "📦 Checking Docker Compose..."
if command -v docker-compose &> /dev/null; then
    echo "✓ Docker Compose installed: $(docker-compose --version)"
else
    echo "✗ Docker Compose not found. Install from https://docker.com"
    exit 1
fi

# Check if services are running
echo ""
echo "🚀 Checking services..."

# Backend
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "✓ Backend running: http://localhost:8080"
else
    echo "✗ Backend not running. Start with: docker-compose up -d"
fi

# Frontend
if curl -s http://localhost:3000 > /dev/null 2>&1; then
    echo "✓ Frontend running: http://localhost:3000"
else
    echo "✗ Frontend not running. Start with: docker-compose up -d"
fi

# Database
if docker-compose exec postgres psql -U postgres -d itinero -c "SELECT 1" > /dev/null 2>&1; then
    echo "✓ Database running: localhost:5432"

    # Count data
    AIRPORTS=$(docker-compose exec -T postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM airports" 2>/dev/null | tail -1 | tr -d ' ')
    FLIGHTS=$(docker-compose exec -T postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM flights" 2>/dev/null | tail -1 | tr -d ' ')

    echo "  - Airports: $AIRPORTS"
    echo "  - Flights: $FLIGHTS"
else
    echo "✗ Database not running. Start with: docker-compose up -d"
fi

echo ""
echo "✅ Verification complete!"
echo ""
echo "Access the application at:"
echo "  Frontend: http://localhost:3000"
echo "  API: http://localhost:8080/api/v1/search"
echo "  Health: http://localhost:8080/health"
