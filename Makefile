BIN := bin/dont-panic-type

.PHONY: build run test e2e

build:
	CGO_ENABLED=0 go build -trimpath -o $(BIN) ./cmd/dont-panic-type

run: build
	./$(BIN)

test:
	go test ./...
	go vet ./...
	node --test web/test/*.test.mjs

e2e:
	go test -tags e2e ./e2e/...
