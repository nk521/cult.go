# Project settings
CMD         := ./cmd/cli
BUILD_DIR   := ./build
CLI_NAME    := cult

# Default target
all: build

# Build both .so and CLI
build: $(CLI_NAME)

# Build the CLI
$(CLI_NAME):
	go build -o $(BUILD_DIR)/$(CLI_NAME) $(CMD)

# Clean up build artifacts
clean:
	rm -rf $(BUILD_DIR)


# Rebuild from scratch
rebuild: clean build
