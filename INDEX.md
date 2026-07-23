# Itinero - Project Index

## 📚 Documentation Files

### Start Here
- **[QUICK_START.txt](./QUICK_START.txt)** - 3-command quick start guide
- **[README.md](./README.md)** - Project overview & features
- **[STARTUP.md](./STARTUP.md)** - Detailed setup & troubleshooting

### Technical Details
- **[BUILD_SUMMARY.md](./BUILD_SUMMARY.md)** - Architecture & implementation
- **[Makefile](./Makefile)** - Convenient commands (use: `make help`)

### Configuration
- **[.env](./.env)** - Environment variables (development)
- **[.env.example](./.env.example)** - Environment template
- **[.gitignore](./.gitignore)** - Git ignore rules

## 🏗️ Backend (Go)

### Entry Point
- **[backend/cmd/api/main.go](./backend/cmd/api/main.go)** - Application initialization

### Configuration
- **[backend/internal/config/config.go](./backend/internal/config/config.go)** - Environment config loader

### Models & Types
- **[backend/internal/model/flight.go](./backend/internal/model/flight.go)** - Domain entities
- **[backend/internal/model/search.go](./backend/internal/model/search.go)** - Search request/response

### Services (Business Logic)
- **[backend/internal/service/search_service.go](./backend/internal/service/search_service.go)** - Search orchestration
- **[backend/internal/service/route_engine.go](./backend/internal/service/route_engine.go)** - Route finding

### Data Access
- **[backend/internal/repository/flight_repo.go](./backend/internal/repository/flight_repo.go)** - Flight queries
- **[backend/internal/repository/route_repo.go](./backend/internal/repository/route_repo.go)** - Route queries

### Algorithms
- **[backend/internal/algorithm/dijkstra.go](./backend/internal/algorithm/dijkstra.go)** - Route optimization

### HTTP Handlers
- **[backend/internal/handler/search.go](./backend/internal/handler/search.go)** - Search endpoint
- **[backend/internal/handler/health.go](./backend/internal/handler/health.go)** - Health check
- **[backend/internal/handler/middleware.go](./backend/internal/handler/middleware.go)** - Middleware

### Database
- **[backend/internal/database/db.go](./backend/internal/database/db.go)** - DB connection & migrations
- **[backend/internal/database/seeder.go](./backend/internal/database/seeder.go)** - Mock data generation
- **[backend/database/schema.sql](./backend/database/schema.sql)** - Database schema

### Build & Dependencies
- **[backend/go.mod](./backend/go.mod)** - Go module definition
- **[backend/go.sum](./backend/go.sum)** - Dependency lock file
- **[backend/Dockerfile](./backend/Dockerfile)** - Docker build

## 🎨 Frontend (React)

### Pages
- **[frontend/src/pages/SearchPage.tsx](./frontend/src/pages/SearchPage.tsx)** - Search form page
- **[frontend/src/pages/SearchPage.css](./frontend/src/pages/SearchPage.css)** - Search styling
- **[frontend/src/pages/ResultsPage.tsx](./frontend/src/pages/ResultsPage.tsx)** - Results page
- **[frontend/src/pages/ResultsPage.css](./frontend/src/pages/ResultsPage.css)** - Results styling

### Core App
- **[frontend/src/App.tsx](./frontend/src/App.tsx)** - Main router
- **[frontend/src/main.tsx](./frontend/src/main.tsx)** - React entry point
- **[frontend/src/App.css](./frontend/src/App.css)** - App styling
- **[frontend/src/index.css](./frontend/src/index.css)** - Global styles

### API & Services
- **[frontend/src/services/api.ts](./frontend/src/services/api.ts)** - API client

### Custom Hooks
- **[frontend/src/hooks/useSearch.ts](./frontend/src/hooks/useSearch.ts)** - Search hook

### Components
- **[frontend/src/components/Common/LoadingSpinner.tsx](./frontend/src/components/Common/LoadingSpinner.tsx)** - Loading indicator
- **[frontend/src/components/Common/ErrorBoundary.tsx](./frontend/src/components/Common/ErrorBoundary.tsx)** - Error handler

### State Management
- **[frontend/src/store/searchStore.ts](./frontend/src/store/searchStore.ts)** - Zustand store

### Utilities
- **[frontend/src/utils/dateHelpers.ts](./frontend/src/utils/dateHelpers.ts)** - Date helpers
- **[frontend/src/utils/priceFormatter.ts](./frontend/src/utils/priceFormatter.ts)** - Price formatting

### Types
- **[frontend/src/types/domain.ts](./frontend/src/types/domain.ts)** - TypeScript interfaces

### Configuration
- **[frontend/package.json](./frontend/package.json)** - Dependencies & scripts
- **[frontend/tsconfig.json](./frontend/tsconfig.json)** - TypeScript config
- **[frontend/tsconfig.node.json](./frontend/tsconfig.node.json)** - Vite TypeScript
- **[frontend/vite.config.ts](./frontend/vite.config.ts)** - Vite configuration
- **[frontend/index.html](./frontend/index.html)** - HTML entry point
- **[frontend/Dockerfile](./frontend/Dockerfile)** - Docker build

## 🐳 Docker & Infrastructure

- **[docker-compose.yml](./docker-compose.yml)** - Full stack orchestration

## 🔧 Scripts

- **[scripts/verify.sh](./scripts/verify.sh)** - Verification script (run with: `bash scripts/verify.sh`)

## 📊 Project Info

- **[.version](./.version)** - Version information
- **[BUILD_SUMMARY.md](./BUILD_SUMMARY.md)** - Complete build summary

---

## 🚀 Quick Commands

```bash
# Start everything
make start

# View logs
make logs

# Test API
make test-api

# Run search test
make test-search

# Database stats
make db-count

# See all commands
make help
```

## 📈 Project Structure at a Glance

```
itinero-new/
├── backend/
│   ├── cmd/api/main.go           ← Start here
│   ├── internal/
│   │   ├── service/              ← Business logic
│   │   ├── algorithm/            ← Dijkstra
│   │   ├── repository/           ← Data access
│   │   ├── handler/              ← HTTP endpoints
│   │   └── model/                ← Domain models
│   ├── database/
│   │   ├── schema.sql            ← DB schema
│   │   └── seeder.go             ← Mock data
│   └── go.mod                    ← Dependencies
├── frontend/
│   ├── src/
│   │   ├── pages/                ← Search & Results
│   │   ├── services/             ← API client
│   │   ├── hooks/                ← Custom hooks
│   │   ├── store/                ← State management
│   │   ├── utils/                ← Helpers
│   │   └── types/                ← TypeScript
│   ├── package.json              ← Dependencies
│   └── vite.config.ts            ← Build config
├── docker-compose.yml            ← Full stack
├── README.md                      ← Overview
├── STARTUP.md                     ← Setup guide
├── QUICK_START.txt                ← Quick start
└── Makefile                       ← Commands
```

## 🎯 Where to Make Changes

### Adding Features
1. Backend endpoint? → `backend/internal/handler/`
2. Business logic? → `backend/internal/service/`
3. Database query? → `backend/internal/repository/`
4. New page? → `frontend/src/pages/`
5. New component? → `frontend/src/components/`
6. New utility? → `frontend/src/utils/`

### Database Changes
- Schema changes → `backend/database/schema.sql`
- Model changes → `backend/internal/model/`
- Query changes → `backend/internal/repository/`

### UI Changes
- Styling → `frontend/src/**/*.css`
- Components → `frontend/src/components/`
- Pages → `frontend/src/pages/`
- Types → `frontend/src/types/domain.ts`

---

## 📖 Reading Order

1. **First time?** → Start with `QUICK_START.txt`
2. **Setting up locally?** → Read `STARTUP.md`
3. **Understanding code?** → Check `BUILD_SUMMARY.md`
4. **Need help?** → See `Makefile` with `make help`
5. **Full details?** → Read `README.md`

---

**Last Updated:** July 23, 2024
**Status:** Phase 1 MVP - Complete ✅
**Ready to:** Deploy or continue development
