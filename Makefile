SHELL := /bin/bash
export DATABASE_URL ?= postgres://app:app@localhost:5432/app?sslmode=disable

.PHONY: up down migrate-up seed proto-gen proto-clean

up:
	docker compose up -d --build

down:
	docker compose down

migrate-up:
	docker run --rm \
	  -v $(PWD)/db/migrations:/migrations \
	  --network host \
	  migrate/migrate:v4.17.0 \
	  -path=/migrations -database "$(DATABASE_URL)" up

seed:
	cat db/seed.sql | docker compose exec -T db psql -U app -d app

# Proto generation using buf
proto-gen:
	buf generate

proto-clean:
	rm -rf api/gen web/gen
