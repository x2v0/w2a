# ═══════════════════════════════════════════════════════════
#  w2a — Makefile
# ═══════════════════════════════════════════════════════════

GO      ?= go
BIN_DIR ?= bin
CMDS    ?= wta

# Examples repo (wta.yaml + fixtures), outside this tool repo.
# Override: make test-all WTA_EXAMPLES=~/path
WTA_EXAMPLES ?= $(HOME)/wta-examples

.PHONY: all build test check test-v fmt vet clean test-all clean-all help

all: build

# ─── Help ────────────────────────────────────────────────────
help:  ## Show this help
	@echo "w2a — Android APK builder (100% on phone)"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  all        Build all binaries (default)"
	@echo "  build      Build all binaries"
	@echo "  test       Run go test ./..."
	@echo "  check      Build + test (one command)"
	@echo "  test-v     Run go test -v ./..."
	@echo "  test-all   Run wta test on examples repo"
	@echo "  fmt        go fmt ./..."
	@echo "  vet        go vet ./..."
	@echo "  clean      rm -rf bin/"
	@echo "  clean-all  clean + [OK]"
	@echo "  apk        Build bin/wta.apk (zip: wta + externals)"
	@echo "  release    apk + git tag + gh release"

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

# ─── APK (zip of bin/wta; NOT an Android APK — wta is a CLI) ───
EXTERNALS := $(HOME)/go/bin/javajive /data/data/com.termux/files/usr/bin/apksigner /data/data/com.termux/files/usr/bin/objcopy /data/data/com.termux/files/usr/bin/strip /data/data/com.termux/files/usr/bin/termux-elf-cleaner /data/data/com.termux/files/usr/bin/apktool /data/data/com.termux/files/usr/bin/jadx

apk: build
	@rm -rf $(BIN_DIR)/externals $(BIN_DIR)/wta.apk
	@mkdir -p $(BIN_DIR)/externals
	@for f in $(EXTERNALS); do \
	  if [ -x "$$f" ]; then cp -L "$$f" $(BIN_DIR)/externals/ 2>/dev/null || true; fi; \
	done
	@cp EXTERNALS.md $(BIN_DIR)/externals/ 2>/dev/null || true
	@cd $(BIN_DIR) && zip -qr wta.apk wta externals
	@echo "[OK] $(BIN_DIR)/wta.apk (zip, not Android; wta + externals: javajive/apksigner/objcopy/strip/termux-elf-cleaner/apktool/jadx)"

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
release: apk
	@V=$(VERSION); \
	  case "$$V" in v*) ;; *) V="v$$V" ;; esac; \
	  git tag -f $$V 2>/dev/null || true; \
	  git push origin $$V 2>&1 || true; \
	  sha256sum $(BIN_DIR)/wta.apk > $(BIN_DIR)/wta.apk.sha256; \
	  gh release create $$V $(BIN_DIR)/wta.apk $(BIN_DIR)/wta.apk.sha256 \
	    --title "$$V" --notes "wta CLI (Go, 100% Termux). wta.apk is a zip (not Android): wta + externals (javajive/apksigner/objcopy/strip/termux-elf-cleaner/apktool/jadx)." \
	    --latest 2>&1 || gh release upload $$V $(BIN_DIR)/wta.apk $(BIN_DIR)/wta.apk.sha256 --clobber; \
	  echo "[OK] release $$V (wta.apk + sha256)"

.PHONY: apk release
