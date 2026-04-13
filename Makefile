#===================#
#== Env Variables ==#
#===================#
DOCKER_COMPOSE_FILE ?= docker-compose.yml
WITH_TTY ?= -t

SWAG := $(shell go env GOPATH)/bin/swag


start:
	@echo "========================="
	@echo "Starting services..."
	@echo "========================="
	sudo docker compose -f ${DOCKER_COMPOSE_FILE} up -d --build
	sudo docker compose -f ${DOCKER_COMPOSE_FILE} ps


stop:
	@echo "========================="
	@echo "Stopping services..."
	@echo "========================="
	sudo  docker compose -f ${DOCKER_COMPOSE_FILE} down --remove-orphans
	sudo  docker compose -f ${DOCKER_COMPOSE_FILE} ps


restart: stop start

setup-env:
	@echo "========================="
	@echo "Setting up environment..."
	@echo "========================="
	cp ./.env.example ./.env

setup: setup-env start

tests-unit:
	go test -tags=unit -v -timeout 10s -count=1 ./... -coverprofile=coverage.out