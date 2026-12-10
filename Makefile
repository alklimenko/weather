BINARY        := bin/weather
LINT_BIN      := bin/golangci-lint
GO            ?= go
GOTOOLCHAIN   ?= $(shell $(GO) env GOVERSION)
GOLANGCI_VER  ?= latest
LINTER        ?= $(if $(wildcard $(LINT_BIN)),$(LINT_BIN),golangci-lint)

.PHONY: all build run test lint vet fmt tidy install-lint clean help

all: build

## build: собрать бинарник в ./bin
build:
	@mkdir -p $(dir $(BINARY))
	$(GO) build -trimpath -o $(BINARY) .

## run: запустить приложение
run:
	$(GO) run .

## test: запустить тесты
test:
	$(GO) test ./...

## lint: запустить линтер (golangci-lint)
lint:
	$(LINTER) run ./...

## vet: запустить go vet
vet:
	$(GO) vet ./...

## fmt: отформатировать код
fmt:
	$(GO) fmt ./...

## tidy: обновить go.mod и go.sum
tidy:
	$(GO) mod tidy

## install-lint: собрать golangci-lint в ./bin под текущую версию Go
install-lint:
	@mkdir -p $(dir $(LINT_BIN))
	GOBIN=$(CURDIR)/bin GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VER)

## clean: удалить собранные артефакты
clean:
	rm -f $(BINARY) $(LINT_BIN)

## help: показать список целей
help:
	@echo "Доступные цели:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //' | awk -F': ' '{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'
