GO ?= go
BUILD_DIR ?= dist
INSTALL_DIR ?= $(HOME)/.local/bin
DATA_DIR ?= $(HOME)/.local/share/awsp

.PHONY: build install help

help:
	@printf '%s\n' 'Targets:' '  make build    Build the awsp binary in $(BUILD_DIR)/awsp' '  make install  Build and install awsp plus shell integration' '  make help     Show this help'

build:
	@mkdir -p "$(BUILD_DIR)"
	$(GO) build -trimpath -o "$(BUILD_DIR)/awsp" ./cmd/awsp

install: build
	@mkdir -p "$(INSTALL_DIR)" "$(DATA_DIR)"
	install -m 755 "$(BUILD_DIR)/awsp" "$(INSTALL_DIR)/awsp"
	install -m 644 shell/awsp.sh "$(DATA_DIR)/awsp.sh"
	@printf 'Installed awsp to %s/awsp\n' "$(INSTALL_DIR)"
	@printf 'Source this file from ~/.bashrc or ~/.zshrc:\n  source "%s/awsp.sh"\n' "$(DATA_DIR)"
