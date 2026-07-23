# Itinero - Startup Guide

## Quick Start (Docker Compose)

### Prerequisites
- Docker Engine 20.10+
- Docker Compose 1.29+

### Steps

1. **Clone/Navigate to project**
   ```bash
   cd itinero-new
   ```

2. **Copy environment file** (optional, already provided)
   ```bash
   cp .env.example .env
   ```
   Or use the provided `.env` file.

3. **Start services**
   ```bash
   docker-compose up -d
   ```

4. **Wait for services to be healthy**
   ```bash
   # Check logs
   docker-compose logs -f
   
   # Wait until you see:
   # ✓ Database connected successfully
   # ✓ Database migrations completed
   # ✓ Database seeded successfully
   # ✓ Starting server on http://localhost:8080
   ```

5. **Access application**
   - **Frontend**: http://localhost:3000
   - **Backend API**: http://localhost:8080/health
   - **Database**: `localhost:5432` (postgres/postgres)

### Verify Installation

```bash
# Check backend health
curl http://localhost:8080/health

# Should return:
# {"status":"ok","service":"itinero-api"}

# Check database
docker-compose exec postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM airports;"
```

## Development Setup (Local)

### Backend Development

Prerequisites:
- Go 1.21+
- PostgreSQL 15+

```bash
# Setup PostgreSQL locally
# macOS: brew install postgresql
# Ubuntu: sudo apt-get install postgresql
# Windows: Download PostgreSQL installer

# Create database
createdb itinero

# Navigate to backend
cd backend

# Copy environment
cp ../.env.example .env.local

# Update .env.local with local database:
# DB_HOST=localhost
# DB_PORT=5432
# DB_USER=<your-postgres-user>

# Install dependencies
go mod download

# Run backend
go run ./cmd/api
```

### Frontend Development

Prerequisites:
- Node.js 18+
- npm or yarn

```bash
# Navigate to frontend
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev

# Frontend runs on http://localhost:5173
# API calls proxy to http://localhost:8080
```

## Project Structure

```
itinero-new/
├── backend/              # Go backend service
│   ├── cmd/api/         # Entry point
│   ├── internal/        # Business logic
│   ├── database/        # Schema & seeder
│   ├── go.mod
│   └── Dockerfile
├── frontend/            # React frontend
│   ├── src/
│   ├── package.json
│   └── Dockerfile
├── docker-compose.yml   # Local dev stack
├── .env                 # Environment variables
└── README.md
```

## Common Commands

### Docker Compose

```bash
# Start all services
docker-compose up -d

# Stop all services
docker-compose down

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f postgres

# Rebuild containers
docker-compose build

# Remove volumes (reset database)
docker-compose down -v

# Access PostgreSQL CLI
docker-compose exec postgres psql -U postgres -d itinero
```

### Backend

```bash
# Run tests
go test ./...

# Build binary
go build -o api ./cmd/api

# Format code
go fmt ./...

# Lint
golangci-lint run
```

### Frontend

```bash
# Development
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview

# Lint
npm run lint

# Run tests
npm test
```

## Troubleshooting

### Database connection refused
```bash
# Check if PostgreSQL is running
docker-compose ps

# Check logs
docker-compose logs postgres

# Rebuild and restart
docker-compose down
docker-compose up -d --build
```

### Backend won't start
```bash
# Check backend logs
docker-compose logs backend

# Common issues:
# 1. Database not ready - wait 10 seconds
# 2. Port 8080 already in use - change SERVER_PORT in .env
# 3. Invalid DSN - check DB credentials in .env
```

### Frontend not connecting to API
```bash
# Check environment
docker-compose exec frontend cat /app/.env

# Rebuild frontend
docker-compose build frontend
docker-compose up -d frontend

# Check network
docker-compose exec frontend curl http://backend:8080/health
```

### Port already in use

If ports 3000, 8080, or 5432 are already in use:

1. Find what's using the port:
   ```bash
   lsof -i :8080  # macOS/Linux
   netstat -ano | findstr :8080  # Windows
   ```

2. Either kill the process or change ports in `.env`:
   ```
   SERVER_PORT=8081
   # And update REACT_APP_API_URL=http://localhost:8081
   ```

## API Testing

### Search flights
```bash
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "JFK",
    "destinations": ["LAX", "MIA"],
    "depart_date": "2024-12-25T00:00:00Z",
    "max_stops": 2,
    "preference_type": "cheapest",
    "cabin_class": "economy"
  }'
```

### Health check
```bash
curl http://localhost:8080/health
```

## Next Steps

1. **Test the search**: 
   - Go to http://localhost:3000
   - Search from JFK to LAX
   - Verify results appear

2. **Seed more data**:
   - Edit `backend/internal/database/seeder.go`
   - Add more flights/airlines
   - Restart backend

3. **Implement features**:
   - Route detail view
   - Price history chart
   - User authentication

## Support

For issues, check:
1. Docker Compose logs: `docker-compose logs`
2. Backend health: `curl http://localhost:8080/health`
3. Database connection: `docker-compose exec postgres psql -U postgres -d itinero -c '\d'`
