BIN := bin/dont-panic-type

.PHONY: build run test e2e

build:
	CGO_ENABLED=0 go build -trimpath -o $(BIN) ./cmd/dont-panic-type

# .env, if there is one, holds the LLM_* variables. It is never committed.
run: build
	@set -a; [ ! -f .env ] || . ./.env; exec ./$(BIN)

test:
	go test ./...
	go vet ./...
	node --test web/test/*.test.mjs

e2e:
	go test -tags e2e ./e2e/...
