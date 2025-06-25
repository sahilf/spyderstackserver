# Variables
LINTER = ./bin/golangci-lint
LINTER_VERSION = v2.1.6

# Default target
all: lint

# Install dependencies
deps: clean
	@echo "Installing dependencies..."
	@if ! [ -x "$(LINTER)" ]; then \
		echo "Installing $(LINTER)..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s $(LINTER_VERSION); \
	fi
	@echo "All dependencies installed."

# Linting
lint:
	@echo "Running linter..."
	$(LINTER) run ./...

fix-lint:
	@echo "Fixing linting issues..."
	$(LINTER) run --fix ./...

# Cleanup
clean:
	@echo "Cleaning up temporary files..."
	@rm -rf bin

# Help
help:
	@echo "Available targets:"
	@echo "  deps       - Install necessary dependencies"
	@echo "  lint       - Check for linting errors"
	@echo "  fixlint    - Automatically fix linting errors"
	@echo "  clean      - Clean up temporary files"
	@echo "  help       - Show this help message"

.PHONY: all deps lint fixlint clean help