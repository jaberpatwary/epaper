.DEFAULT_GOAL := help
.PHONY: help start stop status logs test

help:
	@echo make start  - start the e-paper and its database - http://localhost:8083/epaper
	@echo make stop   - stop both, the AI night editor too
	@echo make status - show whether they are running
	@echo make logs   - follow the e-paper log - press Ctrl+C to quit
	@echo make test   - run the Go tests

start:
	docker compose up -d --build

stop:
	docker compose stop

status:
	docker compose ps

logs:
	docker compose logs -f epaper

test:
	go test ./...
