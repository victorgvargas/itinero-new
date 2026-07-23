# Itinero - Flight Querying System

A sophisticated flight search system that surfaces cheapest flights using multi-day routes, any-to-many destination searches, and complex route optimization.

## Tech Stack

- **Backend**: Go + GORM + PostgreSQL
- **Frontend**: React + TypeScript + Tailwind CSS
- **Infrastructure**: Docker Compose for local development

## Quick Start

### Prerequisites
- Docker & Docker Compose

### Setup

1. Clone the repository
```bash
cd itinero-new
```

2. Copy environment file
```bash
cp .env.example .env
```

3. Start the application
```bash
docker-compose up -d
```

4. Access the application
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Database: localhost:5432

## Project Structure

```
itinero-new/
├── backend/
│   ├── cmd/api/main.go              # API entry point
│   ├── internal/
│   │   ├── handler/                 # HTTP handlers
│   │   ├── service/                 # Business logic
│   │   ├── repository/              # Data access
│   │   ├── model/                   # Domain models
│   │   ├── algorithm/               # Search algorithms
│   │   ├── database/                # DB connection
│   │   └── config/                  # Configuration
│   ├── database/schema.sql          # Database schema
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── pages/                   # Page components
│   │   ├── components/              # Reusable components
│   │   ├── services/                # API client
│   │   ├── hooks/                   # Custom hooks
│   │   └── types/                   # TypeScript types
│   └── Dockerfile
└── docker-compose.yml               # Local dev stack
```

## API Endpoints

### Search Flights
```
POST /api/v1/search
Content-Type: application/json

{
  "origin": "JFK",
  "destinations": ["LAX", "MIA"],
  "depart_date": "2024-12-25T00:00:00Z",
  "max_stops": 2,
  "preference_type": "cheapest",
  "cabin_class": "economy"
}
```

### Health Check
```
GET /health
```

## Development

### Backend Development
```bash
# Inside backend directory
go mod download
go run ./cmd/api
```

### Frontend Development
```bash
# Inside frontend directory
npm install
npm run dev
```

## Database

The PostgreSQL schema includes:
- `airports` - Airport reference data
- `airlines` - Airline reference data
- `flights` - Individual flight segments
- `flight_prices` - Price information by cabin class
- `routes` - Complete itineraries
- `route_segments` - Route composition
- `price_history` - Historical pricing
- `user_searches` - Search history

## Features

### Phase 1: MVP
- ✅ Basic flight search (single or multiple destinations)
- ✅ Dijkstra-based route finding
- ✅ Three preference modes: cheapest, fastest, balanced
- ✅ Search form with filters
- ✅ Results list with sorting
- ✅ Docker Compose setup

### Phase 2: Enhanced Search (Planned)
- Any-to-many routing optimization
- Price history & trend visualization
- In-memory caching
- Advanced filters

### Phase 3: User Features (Planned)
- User authentication
- Saved routes
- Price alerts
- Search history

### Phase 4: Real Data (Planned)
- Third-party API integration (Skyscanner/Amadeus)
- Real-time pricing

## Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd frontend
npm test
```

## Deployment

Build production images:
```bash
docker-compose -f docker-compose.yml build
```

## Environment Variables

See `.env.example` for all configuration options:
- `DB_HOST` - PostgreSQL host
- `DB_PORT` - PostgreSQL port
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name
- `SERVER_PORT` - Backend server port
- `REACT_APP_API_URL` - Frontend API URL

## License

MIT
