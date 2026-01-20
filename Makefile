.PHONY: help up down restart logs ps clean build run test air install-air grafana-open prometheus-open

# Load environment variables from .env.docker
include .env.docker
export

# Docker compose command with file from env
DOCKER_COMPOSE=docker-compose -f $(COMPOSE_FILE)

# Default target
help:
	@echo "Available commands:"
	@echo "  make up              - Start all services in detached mode"
	@echo "  make down            - Stop all services"
	@echo "  make down-v          - Stop all services and remove volumes"
	@echo "  make restart         - Restart all services"
	@echo "  make logs            - View logs from all services"
	@echo "  make logs-f          - Follow logs from all services"
	@echo "  make ps              - Show status of all services"
	@echo "  make clean           - Stop services and remove volumes/networks"
	@echo "  make postgres-logs   - View PostgreSQL logs"
	@echo "  make redis-logs      - View Redis logs"
	@echo "  make elastic-logs    - View Elasticsearch logs"
	@echo "  make prometheus-logs - View Prometheus logs"
	@echo "  make loki-logs       - View Loki logs"
	@echo "  make grafana-logs    - View Grafana logs"
	@echo "  make postgres-cli    - Connect to PostgreSQL CLI"
	@echo "  make redis-cli       - Connect to Redis CLI"
	@echo "  make grafana-open    - Open Grafana in browser (localhost:3000)"
	@echo "  make prometheus-open - Open Prometheus in browser (localhost:9090)"
	@echo "  make build           - Build Go application"
	@echo "  make run             - Run Go application"
	@echo "  make air             - Run Go application with hot reload (Air)"
	@echo "  make test            - Run Go tests"
	@echo "  make deps            - Download Go dependencies"
	@echo "  make install-air     - Install Air for hot reloading"
	@echo ""
	@echo "Current compose file: $(COMPOSE_FILE)"

# Docker Compose commands
up:
	$(DOCKER_COMPOSE) up -d

down:
	$(DOCKER_COMPOSE) down

down-v:
	$(DOCKER_COMPOSE) down -v

restart:
	$(DOCKER_COMPOSE) restart

logs:
	$(DOCKER_COMPOSE) logs

logs-f:
	$(DOCKER_COMPOSE) logs -f

ps:
	$(DOCKER_COMPOSE) ps

clean:
	$(DOCKER_COMPOSE) down -v --remove-orphans
	docker system prune -f

# Service-specific logs
postgres-logs:
	$(DOCKER_COMPOSE) logs -f postgres

redis-logs:
	$(DOCKER_COMPOSE) logs -f redis

elastic-logs:
	$(DOCKER_COMPOSE) logs -f elasticsearch

prometheus-logs:
	$(DOCKER_COMPOSE) logs -f prometheus

loki-logs:
	$(DOCKER_COMPOSE) logs -f loki

grafana-logs:
	$(DOCKER_COMPOSE) logs -f grafana

# CLI access
postgres-cli:
	$(DOCKER_COMPOSE) exec postgres psql -U cityuser -d citydb

redis-cli:
	$(DOCKER_COMPOSE) exec redis redis-cli

# Monitoring UI access
grafana-open:
	@echo "Opening Grafana at http://localhost:3000"
	@echo "Login: admin / Password: admin"
	@which xdg-open > /dev/null && xdg-open http://localhost:3000 || open http://localhost:3000 || echo "Please open http://localhost:3000 in your browser"

prometheus-open:
	@echo "Opening Prometheus at http://localhost:9090"
	@which xdg-open > /dev/null && xdg-open http://localhost:9090 || open http://localhost:9090 || echo "Please open http://localhost:9090 in your browser"

# Go application commands
deps:
	go mod download

build:
	go build -o city-searcher cmd/api/main.go

run:
	go run cmd/api/main.go

air:
	@which air > /dev/null || (echo "Air is not installed. Run 'make install-air' to install it." && exit 1)
	air

install-air:
	@echo "Installing Air..."
	go install github.com/air-verse/air@latest
	@echo "Air installed successfully!"

test:
	go test -v ./...

# Combined commands
dev: up
	@echo "Waiting for services to be ready..."
	@sleep 5
	@make air

stop-all: down
