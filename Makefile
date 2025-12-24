.PHONY: run build clean

# App name
APP_NAME=todolist
BINARY_NAME=bin/$(APP_NAME)

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	@go build -o $(BINARY_NAME) .
	@echo "Build complete: $(BINARY_NAME)"

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	@go run .

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin
	@echo "Clean complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@echo "Dependencies installed"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p bin
	@GOOS=linux GOARCH=amd64 go build -o bin/todolist-linux-amd64 .
	@GOOS=darwin GOARCH=amd64 go build -o bin/todolist-darwin-amd64 .
	@GOOS=darwin GOARCH=arm64 go build -o bin/todolist-darwin-arm64 .
	@GOOS=windows GOARCH=amd64 go build -o bin/todolist-windows-amd64.exe .
	@echo "Build complete for all platforms"
