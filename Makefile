GO ?= go

.PHONY: fmt test race vet build run migrate seed check

fmt:
	$(GO)fmt -w cmd internal tests

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

build:
	$(GO) build ./...

run:
	$(GO) run ./cmd/server

migrate:
	psql "$${DATABASE_URL}" -f migrations/001_workflow.sql

seed:
	psql "$${DATABASE_URL}" -f scripts/seed.sql

check: fmt test vet build
