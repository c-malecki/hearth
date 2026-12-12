# Hearth — common tasks. See docs/developer/development.md.
#
#   make            build everything into ./hearth
#   make dev        run the Go server (:8081) and the web dev server (:5173) together
#   make check      everything CI would run: formatting, vet, lint, type check, tests
#   make demo       a fresh made-up household in ./demo-data, served on :8081
#   make e2e        end-to-end tests in Chrome against a fresh demo on :8099
#   make firmware   build the jewel node firmware with ESP-IDF (you flash it yourself)

GO      ?= go
NPM     ?= npm
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
IDF_PATH ?= $(HOME)/esp/esp-idf
FIRMWARE ?= firmware/jewel-node

.PHONY: all build web api-types dev serve demo check fmt-check test test-go test-web e2e firmware lint fmt clean

all: build

build: web
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o hearth ./cmd/hearth

web: web/node_modules
	cd web && $(NPM) run build

web/node_modules: web/package.json web/package-lock.json
	cd web && $(NPM) ci
	@touch $@

# Regenerate the web app's API types after changing internal/api/openapi.yaml.
api-types: web/node_modules
	cd web && $(NPM) run api-types

dev: web/node_modules
	@echo "Go server on http://127.0.0.1:8081, web app on http://localhost:5173 (open this one)"
	@trap 'kill 0' INT TERM; \
	  $(GO) run ./cmd/hearth -data ./data & \
	  (cd web && $(NPM) run dev) & \
	  wait

serve: build
	./hearth -data ./data

demo: build
	rm -rf ./demo-data
	./hearth seed-demo -data ./demo-data
	./hearth -data ./demo-data

check: fmt-check test lint

fmt-check:
	@out=$$(gofmt -l cmd internal); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

test: test-go test-web

test-go:
	$(GO) vet ./...
	$(GO) test ./...

test-web: web/node_modules
	cd web && $(NPM) run typecheck && $(NPM) test

lint: web/node_modules
	cd web && $(NPM) run lint

# End-to-end tests in a real browser against a demo server (see web/e2e).
e2e: build
	cd web && $(NPM) run e2e

# Build the jewel node firmware (ESP-IDF v5.5). It never flashes: see docs/developer/agents.md.
firmware:
	@if [ ! -f "$(IDF_PATH)/export.sh" ]; then echo "ESP-IDF not found at $(IDF_PATH): install v5.5 (docs/developer/agents.md) or set IDF_PATH"; exit 1; fi
	@if [ ! -d "$(FIRMWARE)" ]; then echo "No firmware yet: $(FIRMWARE) doesn't exist"; exit 1; fi
	cd $(FIRMWARE) && bash -c '. "$(IDF_PATH)/export.sh" >/dev/null && idf.py build'

fmt: web/node_modules
	gofmt -w cmd internal
	cd web && $(NPM) run format

clean:
	rm -rf hearth internal/webui/dist/app web/test-results web/playwright-report
