GO ?= go
TOPIC ?=

ifeq ($(strip $(TOPIC)),)
PKG := ./exercises/...
else
PKG := ./exercises/$(TOPIC)/...
endif

.PHONY: help test test-race bench verify progress build vet vet-exercises lint fmt fmt-check server fetch-monaco docker-up docker-down

help:
	@echo "go-interview-prep"
	@echo ""
	@echo "  make test                  run all exercise tests"
	@echo "  make test TOPIC=slices     run one topic only"
	@echo "  make test-race             run tests with the race detector"
	@echo "  make bench                 run benchmarks"
	@echo "  make progress              show how many tasks you have solved"
	@echo "  make server                run the web UI locally"
	@echo "  make fetch-monaco          download Monaco editor for offline web UI"
	@echo "  make docker-up             build and run the web UI in Docker"
	@echo "  make docker-down           stop the Docker web UI"
	@echo "  make build                 check that every stub still compiles"
	@echo "  make verify                run exercise tests against solutions/ (maintainers)"
	@echo "  make vet                   go vet on solutions, tooling and helpers"
	@echo "  make vet-exercises         go vet on exercises (may flag planted bugs - that is the point)"
	@echo "  make lint                  golangci-lint, if it is installed"
	@echo "  make fmt                   gofmt -w on the repository"
	@echo ""
	@echo "Topics: slices maps strings structs interfaces errors closures generics concurrency contextpkg syncprim stdlib"

test:
	$(GO) test $(PKG)

test-race:
	$(GO) test -race $(PKG)

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(PKG)

progress:
	@$(GO) run ./cmd/progress $(if $(TOPIC),--topic=$(TOPIC),)

server:
	$(GO) run ./cmd/server

fetch-monaco:
	@./scripts/fetch-monaco.sh

docker-up:
	docker compose up --build

docker-down:
	docker compose down

build:
	$(GO) build ./...

verify:
	@./scripts/verify.sh

# Exercises are excluded on purpose: `fix` tasks contain deliberate bugs, and
# some of them are exactly the kind of mistake vet is built to catch.
vet:
	$(GO) vet ./solutions/... ./cmd/... ./internal/...

vet-exercises:
	$(GO) vet ./exercises/... || true

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint is not installed - skipping."; \
		echo "It is optional and is not a module dependency."; \
		echo "See https://golangci-lint.run/welcome/install/ if you want it."; \
	fi

fmt:
	$(GO) fmt ./...

fmt-check:
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then echo "not gofmt'ed:"; echo "$$out"; exit 1; fi
