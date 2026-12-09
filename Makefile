# ackyEdit build
#   make            build ./ackyedit for this machine
#   make dist       macOS + Linux binaries (amd64 & arm64) and .tar.gz archives in dist/

BINARY    := ackyedit
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS   := -s -w -X main.version=$(VERSION)
PLATFORMS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64
DIST      := dist

.PHONY: all build test vet install dist checksums screenshots clean help

all: build

build: ## build ./ackyedit for this machine
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

test: ## run all tests
	go test ./...

vet: ## go vet + gofmt check
	go vet ./...
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

install: ## install into $GOPATH/bin
	go install -trimpath -ldflags "$(LDFLAGS)" .

dist: clean-dist ## cross-compile macOS + Linux into dist/
	@mkdir -p $(DIST)
	@set -e; for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		name=$(BINARY)-$(VERSION)-$$os-$$arch; \
		echo "building $$name"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
			go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$$name/$(BINARY) .; \
		cp README.md LICENSE $(DIST)/$$name/; \
		tar -C $(DIST) -czf $(DIST)/$$name.tar.gz $$name; \
	done
	@$(MAKE) --no-print-directory checksums
	@ls -1 $(DIST)

checksums:
	@cd $(DIST) && shasum -a 256 *.tar.gz > SHA256SUMS

screenshots: ## regenerate README screenshots from the real renderer
	SCREENSHOTS=$(CURDIR)/docs/images go test ./internal/editor -run Screenshots -count=1

clean-dist:
	rm -rf $(DIST)

clean: clean-dist ## remove build output
	rm -f $(BINARY)

help:
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'
