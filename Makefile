.PHONY: build test clean install lint fmt tidy

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

# Build the CLI
build:
	go build $(LDFLAGS) -o bin/mermaigo ./cmd/mermaigo

# Install the CLI
install:
	go install $(LDFLAGS) ./cmd/mermaigo

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Tidy dependencies
tidy:
	go mod tidy

# Cross-platform builds
build-all: clean
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/mermaigo-darwin-amd64 ./cmd/mermaigo
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/mermaigo-darwin-arm64 ./cmd/mermaigo
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/mermaigo-linux-amd64 ./cmd/mermaigo
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/mermaigo-linux-arm64 ./cmd/mermaigo
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/mermaigo-windows-amd64.exe ./cmd/mermaigo

# Run a quick sanity check
sanity:
	@echo 'graph TD; A-->B' | go run ./cmd/mermaigo

# Generate sample output
samples:
	@mkdir -p samples
	@echo 'graph TD; A[Start]-->B[End]' | go run ./cmd/mermaigo -theme tokyo-night > samples/flowchart.svg
	@echo "Generated samples/flowchart.svg"
