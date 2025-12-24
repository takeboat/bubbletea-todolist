.PHONY: run build clean deps fmt build-all
 
# App name
APP_NAME=todolist
# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(APP_NAME) .
	@echo "Build complete: $(APP_NAME)"

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	@go run .

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf ${APP_NAME}
	@echo "Clean complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@echo "Dependencies installed"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@GOOS=linux GOARCH=amd64 go build -o todolist-linux-amd64 .
	@GOOS=windows GOARCH=amd64 go build -o todolist-windows-amd64.exe .
	@echo "Build complete for all platforms"
