.PHONY: build run demo clean test

build:
	@echo "Building batch-poc..."
	@go build -o bin/batch-poc ./cmd/batch-poc
	@echo "✓ Build complete: bin/batch-poc"

run: build
	@./bin/batch-poc

demo: build
	@chmod +x examples/demo.sh
	@./examples/demo.sh

test:
	@go test ./...

clean:
	@rm -rf bin/

install: build
	@echo "Installing to /usr/local/bin..."
	@sudo cp bin/batch-poc /usr/local/bin/
	@echo "✓ Installed"

fmt:
	@go fmt ./...

vet:
	@go vet ./...

deps:
	@go mod download
	@go mod tidy
