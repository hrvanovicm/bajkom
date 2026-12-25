MODULE_DIR := bajkom
BIN_DIR := bin

VERSION=0.0.1

LDFLAGS := -X 'bajkom.ba/bajkom/internal.Version=$(VERSION)'

.PHONY: install build run lint format vet test ci clean

install:
	@echo "Installing golangci-lint (v1.64.6)..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.6
	@echo "Installing golang-migrate (v4.20.1)..."
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1

build:
	@echo "Compiling for linux, windows and macOS..."
	@mkdir -p $(BIN_DIR)
	cd $(MODULE_DIR) && GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-linux-arm ./cmd/bajkomd
	cd $(MODULE_DIR) && GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-linux-amd64 ./cmd/bajkomd
	cd $(MODULE_DIR) && GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-windows-arm.exe ./cmd/bajkomd
	cd $(MODULE_DIR) && GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-windows-amd64.exe ./cmd/bajkomd
	cd $(MODULE_DIR) && GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-mac-arm ./cmd/bajkomd
	cd $(MODULE_DIR) && GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o ../$(BIN_DIR)/bajkomd-mac-amd64 ./cmd/bajkomd

run:
	cd $(MODULE_DIR) && go run ./cmd/bajkomd

lint:
	@echo "Running go lint"
	cd $(MODULE_DIR) && golangci-lint run

format:
	@echo "Formating the code with applied code simplification and write instead returning just result..."
	gofmt -s -w ./$(MODULE_DIR)

vet:
	@echo "Analyzing the code using go vet..."
	cd $(MODULE_DIR) && go vet ./...

test:
	@echo "Running go tests with detailed output and race condition detections."
	cd $(MODULE_DIR) && go test ./...

ci: vet test build

clean:
	@echo "Removing compiled files."
	rm -rf $(BIN_DIR)
