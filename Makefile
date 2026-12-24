BIN := bin/dont-panic-type

.PHONY: build run test e2e screenshots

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

# The pictures of docs/MANUAL.md, taken from the app with invented data.
screenshots:
	SCREENSHOTS=$(CURDIR)/docs/images go test -tags e2e -count=1 -run TestScreenshots ./e2e/
