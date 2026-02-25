.PHONY: help dev-backend dev-frontend docker-up docker-down test

help:
	@echo "Available targets:"
	@echo "  make dev-backend   - Run backend locally"
	@echo "  make dev-frontend  - Run frontend locally"
	@echo "  make docker-up     - Start all services with Docker Compose"
	@echo "  make docker-down   - Stop all Docker services"
	@echo "  make test          - Run backend unit tests"

dev-backend:
	cd backend && make run

dev-frontend:
	cd frontend && npm install && npm run dev

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

test:
	cd backend && make test
