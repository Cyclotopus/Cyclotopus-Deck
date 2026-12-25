APP_DAEMON  := agentd
APP_CLI     := agentctl
BIN_DIR     := bin
DIST_DIR    := dist

# Injeta versão (tag git ou dev) e data do build (YYYY-MM-DD) para validação de updates_until
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE  ?= $(shell date -u +%Y-%m-%d)
MODULE      := $(shell go list -m 2>/dev/null)

# Ajuste o package path caso seu internal/license use outro nome de módulo
LDFLAGS     := -s -w \
	-X '$(MODULE)/internal/license.Version=$(VERSION)' \
	-X '$(MODULE)/internal/license.BuildDate=$(BUILD_DATE)'

.PHONY: help build build-daemon build-cli test test-race scan sessions clean cross-build

help:
	@echo "Targets disponíveis:"
	@echo "  make build        - Compila agentd e agentctl em ./$(BIN_DIR)/ com Version e BuildDate"
	@echo "  make test         - Roda todos os testes unitários (go test ./...)"
	@echo "  make test-race    - Roda testes com detector de race condition"
	@echo "  make scan         - Executa agentctl scan para listar agentes instalados no PATH"
	@echo "  make sessions     - Executa agentctl sessions para listar sessões tmux (ag-*)"
	@echo "  make cross-build  - Compila binários para Linux (amd64/arm64) e macOS (arm64/amd64)"
	@echo "  make clean        - Remove ./$(BIN_DIR)/ e ./$(DIST_DIR)/"

build: build-daemon build-cli

build-daemon:
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_DAEMON) ./cmd/$(APP_DAEMON)

build-cli:
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_CLI) ./cmd/$(APP_CLI)

test:
	go test -v ./...

test-race:
	go test -race ./...

scan: build-cli
	./$(BIN_DIR)/$(APP_CLI) scan

sessions: build-cli
	./$(BIN_DIR)/$(APP_CLI) sessions

cross-build:
	@mkdir -p $(DIST_DIR)
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_CLI)-linux-amd64 ./cmd/$(APP_CLI)
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_CLI)-linux-arm64 ./cmd/$(APP_CLI)
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_CLI)-darwin-arm64 ./cmd/$(APP_CLI)
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_CLI)-darwin-amd64 ./cmd/$(APP_CLI)
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_DAEMON)-linux-amd64 ./cmd/$(APP_DAEMON)
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_DAEMON)-darwin-arm64 ./cmd/$(APP_DAEMON)

clean:
	rm -rf $(BIN_DIR) $(DIST_DIR)