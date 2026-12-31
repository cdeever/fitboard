# fitboardd - reads the owner's activities from Garmin and keeps them.
SHELL := /bin/bash

BIN_DIR ?= $(CURDIR)/bin
KEY     ?= $(CURDIR)/../../.garmin-key
DB      ?= $(CURDIR)/fitboard.db

ON      ?=

# The tenant's backend workload, from `terraform output backend`; x86-64.
HOST    ?= tenant@backend.fitboard.mobile.deevnet.net

.PHONY: help build test check fmt run once show clean linux deploy key logs status

help:
	@echo "fitboardd - available targets"
	@echo
	@echo "  build   build fitboardd into $(BIN_DIR)"
	@echo "  test    unit tests; none calls Garmin"
	@echo "  check   fmt check, vet, and the tests"
	@echo "  once    read Garmin once into DB=$(DB), with the key in KEY="
	@echo "  show    print the running numbers from DB; ON=2026-07-04 for a past day"
	@echo "  run     keep reading, every 15 minutes"
	@echo
	@echo "On the workload, $(HOST):"
	@echo "  deploy  build for it, install under systemd, and restart"
	@echo "  key     asks for the Garmin key, writes it to OpenBao, and deploys"
	@echo "  status  the service, and the running numbers from its store"
	@echo "  logs    follow its log"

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

linux:
	mkdir -p "$(BIN_DIR)/linux"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$(BIN_DIR)/linux/fitboardd" ./cmd/fitboardd

deploy: linux
	deploy/deploy.sh "$(HOST)" "$(BIN_DIR)/linux/fitboardd"

key:
	@$(MAKE) --no-print-directory -C ../../infra garmin-key
	@$(MAKE) --no-print-directory deploy

status:
	@ssh "$(HOST)" "systemctl status fitboardd fitboardd-secrets --no-pager -n 5; sudo test -s /var/lib/fitboardd/fitboard.db && sudo env FB_DB=/var/lib/fitboardd/fitboard.db /usr/local/bin/fitboardd -show || echo 'no numbers yet'"

logs:
	ssh "$(HOST)" sudo journalctl -u fitboardd -n 50 -f

clean:
	rm -rf "$(BIN_DIR)"
