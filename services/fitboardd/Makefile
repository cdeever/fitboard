# fitboardd - reads the owner's activities from Garmin and keeps them.
SHELL := /bin/bash

BIN_DIR ?= $(CURDIR)/bin
KEY     ?= $(CURDIR)/../../.garmin-key
DB      ?= $(CURDIR)/fitboard.db

ON      ?=

.PHONY: help build test check fmt run once show clean

help:
	@echo "fitboardd - available targets"
	@echo
	@echo "  build   build fitboardd into $(BIN_DIR)"
	@echo "  test    unit tests; none calls Garmin"
	@echo "  check   fmt check, vet, and the tests"
	@echo "  once    read Garmin once into DB=$(DB), with the key in KEY="
	@echo "  show    print the running numbers from DB; ON=2026-07-04 for a past day"
	@echo "  run     keep reading, every 15 minutes"

build:
	mkdir -p "$(BIN_DIR)"
	CGO_ENABLED=0 go build -trimpath -o "$(BIN_DIR)/fitboardd" ./cmd/fitboardd

test:
	go test ./...

fmt:
	gofmt -w .

check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

once run:
	FB_GARMIN_KEY_FILE="$(KEY)" FB_DB="$(DB)" go run ./cmd/fitboardd $(if $(filter once,$@),-once)

show:
	FB_DB="$(DB)" go run ./cmd/fitboardd -show $(if $(ON),-on "$(ON)")

clean:
	rm -rf "$(BIN_DIR)"
