.PHONY: help up down logs build backend frontend seed clean

help:
	@echo "Makefile for VulnMgr"
	@echo "  make up        - docker-compose up -d"
	@echo "  make down      - docker-compose down"
	@echo "  make logs      - tail logs"
	@echo "  make build     - build images"
	@echo "  make backend   - run backend locally"
	@echo "  make frontend  - run frontend locally"
	@echo "  make seed      - seed default admin"
	@echo "  make clean     - remove build artifacts"

up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f --tail=200

build:
	docker-compose build

backend:
	cd backend && go run cmd/server/main.go

frontend:
	cd frontend && npm run dev

seed:
	cd backend && go run cmd/seed/main.go

clean:
	rm -rf backend/bin frontend/.next frontend/node_modules
