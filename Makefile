.PHONY: help start stop logs restart reset build test verify clean

help:
	@echo "Itinero - Flight Search Engine"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  start        Start all services (docker-compose up -d)"
	@echo "  stop         Stop all services (docker-compose down)"
	@echo "  restart      Restart all services"
	@echo "  reset        Reset database and restart"
	@echo "  logs         View logs (use: make logs FILTER=backend)"
	@echo "  build        Build all docker images"
	@echo "  verify       Verify installation"
	@echo "  clean        Remove all containers and volumes"
	@echo "  test-api     Test API endpoint"
	@echo "  shell        Open backend shell"
	@echo "  db-shell     Open database shell"

start:
	@echo "Starting Itinero services..."
	docker-compose up -d
	@echo "✓ Services starting. Wait 30 seconds for database initialization."
	@echo "  Frontend: http://localhost:3000"
	@echo "  API: http://localhost:8080/health"

stop:
	@echo "Stopping Itinero services..."
	docker-compose down

restart: stop start

reset:
	@echo "Resetting database..."
	docker-compose down -v
	docker-compose up -d
	@echo "✓ Database reset complete."

logs:
	docker-compose logs -f $(FILTER)

build:
	@echo "Building services..."
	docker-compose build

verify:
	@bash scripts/verify.sh

clean:
	@echo "Cleaning up containers and volumes..."
	docker-compose down -v
	@echo "✓ Cleanup complete."

test-api:
	@echo "Testing API endpoint..."
	curl -s http://localhost:8080/health | python3 -m json.tool || echo "API not responding"

test-search:
	@echo "Testing flight search..."
	curl -s -X POST http://localhost:8080/api/v1/search \
		-H "Content-Type: application/json" \
		-d '{"origin":"JFK","destinations":["LAX"],"depart_date":"2024-12-25T08:00:00Z","max_stops":2,"preference_type":"cheapest","cabin_class":"economy"}' | python3 -m json.tool | head -50

shell:
	docker-compose exec backend sh

db-shell:
	docker-compose exec postgres psql -U postgres -d itinero

db-count:
	@echo "Database statistics:"
	@docker-compose exec -T postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM airports;" 2>/dev/null | tail -1 | xargs -I {} echo "Airports: {}"
	@docker-compose exec -T postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM flights;" 2>/dev/null | tail -1 | xargs -I {} echo "Flights: {}"
	@docker-compose exec -T postgres psql -U postgres -d itinero -c "SELECT COUNT(*) FROM flight_prices;" 2>/dev/null | tail -1 | xargs -I {} echo "Prices: {}"

status:
	docker-compose ps

version:
	@echo "Itinero - Flight Search Engine"
	@echo "Backend: Go 1.21 + GORM + PostgreSQL"
	@echo "Frontend: React 18 + TypeScript + Vite"
	@echo "Version: Phase 1 MVP - 100% Complete"
