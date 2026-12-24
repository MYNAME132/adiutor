BINARY_NAME := assist
INSTALL_DIR := $(HOME)/.local/bin
BUILD_DIR   := ./tmp

.PHONY: build install uninstall

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/cli

install:
	go build -o $(INSTALL_DIR)/$(BINARY_NAME) ./cmd/cli
	@echo "Installed: $(INSTALL_DIR)/$(BINARY_NAME)"

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Removed: $(INSTALL_DIR)/$(BINARY_NAME)"
