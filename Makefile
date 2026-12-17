# ═══════════════════════════════════════════════════════════
#  w2a — Makefile
# ═══════════════════════════════════════════════════════════

GO      ?= go
BIN_DIR ?= bin
CMDS    ?= wta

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
	@echo "  fmt        go fmt ./..."
	@echo "  vet        go vet ./..."
	@echo "  clean      rm -rf bin/"
	@echo "  clean-all  clean + [OK]"
	@echo "  apk        Build bin/wta.apk (zip: wta + externals)"
	@echo "  pkg        Build .deb (Termux package, dpkg-deb)"
	@echo "  release    apk + pkg + gh release + wta-repo (gh-pages)"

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

clean-all: clean
	@echo "[OK] bin/ cleaned"

# ─── APK (zip of bin/wta; NOT an Android APK — wta is a CLI) ───
# Termux (alpha): hardcoded paths. Other platforms (linux/amd64, darwin, windows) — after alpha.
ifeq ($(GOOS),android)
EXTERNALS := $(HOME)/go/bin/javajive /data/data/com.termux/files/usr/bin/apksigner /data/data/com.termux/files/usr/bin/objcopy /data/data/com.termux/files/usr/bin/strip /data/data/com.termux/files/usr/bin/termux-elf-cleaner /data/data/com.termux/files/usr/bin/apktool /data/data/com.termux/files/usr/bin/jadx
else
EXTERNALS := $(HOME)/go/bin/javajive
endif

VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo dev)

apk: build
	@rm -rf $(BIN_DIR)/externals $(BIN_DIR)/wta.apk
	@mkdir -p $(BIN_DIR)/externals
	@for f in $(EXTERNALS); do \
	  if [ -x "$$f" ]; then cp -L "$$f" $(BIN_DIR)/externals/ 2>/dev/null || true; fi; \
	done
	@cp EXTERNALS.md $(BIN_DIR)/externals/ 2>/dev/null || true
	@cd $(BIN_DIR) && zip -qr wta.apk wta externals
	@echo "[OK] $(BIN_DIR)/wta.apk (zip, not Android; wta + externals: javajive/apksigner/objcopy/strip/termux-elf-cleaner/apktool/jadx)"


# ─── pkg: .deb (Termux package) ─────────────────────────────
# Builds wta_<ver>_<arch>.deb from wta.yml via dpkg-deb.
# Alpha: Architecture=aarch64 (from wta.yml). Other platforms — after alpha.
PKG_NAME    := $(shell python3 -c 'import re;print(re.search(r"Package:\s*(\S+)",open("wta.yml").read()).group(1))')
PKG_VERSION := $(shell python3 -c 'import re;print(re.search(r"Version:\s*(\S+)",open("wta.yml").read()).group(1))')
PKG_ARCH    := $(shell python3 -c 'import re;print(re.search(r"Architecture:\s*(\S+)",open("wta.yml").read()).group(1))')
PKG_DEB     := $(PKG_NAME)_$(PKG_VERSION)_$(PKG_ARCH).deb

pkg: build
	@python3 scripts/pkg.py
	@echo "[OK] $(BIN_DIR)/$(PKG_DEB)"

# ─── release: apk + pkg + gh release + x2v0/wta-repo (gh-pages) ───
# Primary channel: https://x2v0.github.io/wta-repo/ (pkg install wta)
# Secondary: gh release (x2v0/w2a) — .apk zip + .deb + .sha256
release: apk pkg
	@python3 scripts/release_pages.py $(VERSION)
	@echo "[OK] release $(VERSION)"

.PHONY: all build test check test-v fmt vet clean clean-all apk pkg release help
