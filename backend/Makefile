# Run from this directory (`make -C backend` from the repo root works).
# Paths stay relative. Make's dir/patsubst helpers split on spaces, and this
# checkout lives in a directory whose name contains one.
SHELL := /bin/sh

SERVICES := api-gateway identity billing membership passport metering payments documents calendar history media notification content
DB_SERVICES := identity billing membership passport metering payments documents calendar history media notification content
MIGRATE_IMAGE := migrate/migrate:v4.18.2
NETWORK := kvartirnik
COMPOSE := docker compose -p kvartirnik
ARCH_LINT := go run github.com/fe3dback/go-arch-lint@v1.19.3
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
SQLC ?= sqlc
BUF ?= buf
E2E := cd tests/e2e && uv run

PING_TARGETS := \
	api-gateway:8080 \
	identity:18081 \
	billing:18082 \
	membership:18083 \
	passport:18084 \
	metering:18085 \
	payments:18086 \
	documents:18087 \
	calendar:18088 \
	history:18089 \
	media:18090 \
	notification:18091 \
	content:18092

.PHONY: help build fmt fmt-check lint arch vuln generate generate-check test test-integration \
	cover e2e e2e-lint check check-all up down logs migrate ping

help:
	@echo "check       generate + fmt-check + lint + arch + unit tests (before every commit)"
	@echo "check-all   check + govulncheck + integration tests + docker stack + e2e (before a PR)"
	@echo "up/migrate/ping/down/logs  local docker stack"

build:
	@set -eu; \
	mkdir -p bin; \
	for s in $(SERVICES); do \
		echo "==> $$s"; \
		go build -o "bin/$$s" "./cmd/$$s"; \
	done

fmt:
	golangci-lint fmt
	$(E2E) ruff format .

fmt-check:
	golangci-lint fmt --diff

lint:
	golangci-lint run ./...
	$(BUF) lint
	$(BUF) format --diff --exit-code

arch:
	$(ARCH_LINT) check

vuln:
	$(GOVULNCHECK) ./...

generate:
	go generate ./...
	$(SQLC) generate
	$(BUF) generate

# CI only: on a clean checkout any change after generate means stale code.
generate-check: generate
	@test -z "$$(git status --porcelain -- .)" || { git status --porcelain -- .; echo "generated code is stale: run make generate and commit"; exit 1; }

test:
	go test -race -shuffle=on -count=1 ./...

test-integration:
	go test -tags=integration -race -count=1 -timeout=15m ./...

cover:
	go test -tags=integration -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

e2e-lint:
	$(E2E) ruff check .
	$(E2E) ruff format --check .

e2e:
	$(E2E) pytest

check: generate fmt-check lint arch test

check-all: check vuln test-integration e2e-lint
	$(MAKE) up
	$(MAKE) migrate
	$(MAKE) ping
	$(MAKE) e2e

up:
	$(COMPOSE) up --build -d --wait --wait-timeout 300

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f --tail=200

migrate:
	@set -eu; \
	for s in $(DB_SERVICES); do \
		echo "==> migrate $$s"; \
		docker run --rm --network $(NETWORK) \
			-v "$(CURDIR)/migrations/$$s:/migrations:ro" \
			$(MIGRATE_IMAGE) \
			-path=/migrations \
			-database "postgres://$$s:$$s-draft@$$s-db:5432/$$s?sslmode=disable" \
			up; \
	done

ping:
	@set -eu; \
	fail=0; \
	for item in $(PING_TARGETS); do \
		name=$${item%%:*}; \
		port=$${item##*:}; \
		if ! body=$$(curl -fsS "http://127.0.0.1:$$port/ping"); then \
			echo "FAIL $$name"; \
			fail=1; \
			continue; \
		fi; \
		printf '%s' "$$body" | grep -q "\"service\":\"$$name\"" || { echo "FAIL $$name unexpected $$body"; fail=1; continue; }; \
		printf '%s' "$$body" | grep -q "\"status\":\"ok\"" || { echo "FAIL $$name unexpected $$body"; fail=1; continue; }; \
		echo "ok $$name $$body"; \
	done; \
	exit $$fail
