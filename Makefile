# ═══════════════════════════════════════════════════════════
#  w2a — Makefile
#  Go APK builder (wta) + pure-Go signer (wta-signapk)
# ═══════════════════════════════════════════════════════════

GO      ?= go
BIN_DIR ?= bin
CMDS    := wta wta-signapk

# Examples repo (wta.yaml + fixtures), outside this tool repo.
# Override: make test-all WTA_EXAMPLES=~/path
WTA_EXAMPLES ?= $(HOME)/wta-examples

.PHONY: all build test check test-v fmt vet clean test-all clean-all

all: build

# ─── Build ───────────────────────────────────────────────────
build:
	@mkdir -p $(BIN_DIR)
	@for c in $(CMDS); do \
		echo "==> building $$c"; \
		$(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$$c ./cmd/$$c || exit 1; \
	done

# ─── Test / lint ─────────────────────────────────────────────
test:
	$(GO) test ./...

check: build test  ## Build all binaries + run tests (one command)
	@echo "✅ w2a check passed"

test-v:
	$(GO) test -v ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf $(BIN_DIR)

# ─── Run wta on the examples repo (x2v0/wta-examples) ───
# Prereq: git clone https://github.com/x2v0/wta-examples $(WTA_EXAMPLES)
test-all: build
	@echo ""
	@echo "═══ wta test $(WTA_EXAMPLES)/ ═══"
	@if [ ! -d "$(WTA_EXAMPLES)" ]; then \
		echo "❌ $(WTA_EXAMPLES) not found."; \
		echo "   git clone https://github.com/x2v0/wta-examples $(WTA_EXAMPLES)"; \
		exit 1; \
	fi
	$(BIN_DIR)/wta test $(WTA_EXAMPLES)/

clean-all: clean
	@echo "[OK] bin/ cleaned"
