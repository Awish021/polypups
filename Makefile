.PHONY: compose-up prod-up dev-up test

compose-up:
	@$(MAKE) prod-up

prod-up:
	docker compose up --build

dev-up:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build

test:
	go test ./...
