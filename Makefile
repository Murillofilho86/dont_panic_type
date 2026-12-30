BIN := bin/dont-panic-type

.PHONY: build install uninstall run test e2e screenshots

build:
	CGO_ENABLED=0 go build -trimpath -o $(BIN) ./cmd/dont-panic-type

# Installs for your user only; PREFIX=/usr/local (as root) installs for everyone.
PREFIX ?= $(HOME)/.local

install: build
	install -Dm755 $(BIN) $(PREFIX)/bin/dont-panic-type
	install -Dm644 web/css/icon.svg $(PREFIX)/share/icons/hicolor/scalable/apps/dont-panic-type.svg
	mkdir -p $(PREFIX)/share/applications
	sed 's|@BIN@|$(PREFIX)/bin/dont-panic-type|' packaging/dont-panic-type.desktop > $(PREFIX)/share/applications/dont-panic-type.desktop

uninstall:
	rm -f $(PREFIX)/bin/dont-panic-type $(PREFIX)/share/icons/hicolor/scalable/apps/dont-panic-type.svg $(PREFIX)/share/applications/dont-panic-type.desktop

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
