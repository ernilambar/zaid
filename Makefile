BINARY  := zaid
PKG     := ./cmd/zaid

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

# Package patterns for vet, lint and test. Keep these relative so golangci-lint can
# consume them too; node_modules/flatted ships a Go package, so it is never matched.
GO_PKGS := ./cmd/... ./internal/...
GO_FILES := $(shell git ls-files -co --exclude-standard '*.go')

GOLANGCI_LINT_VERSION ?= v2.15.0
BIN_DIR               := .bin
GOLANGCI_LINT         := $(shell command -v golangci-lint 2>/dev/null || echo $(BIN_DIR)/golangci-lint)

.PHONY: all build install test contract diff fmt vet lint check tools clean

all: check

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) $(PKG)

install:
	go install -trimpath -ldflags "$(LDFLAGS)" $(PKG)

test:
	go test $(GO_PKGS)

# Golden contract suite (testdata/) run against the Go binary; needs bun and node.
contract: build
	ZAID_BIN=$(CURDIR)/$(BINARY) node --test test/contract.test.mjs

# Differential suite: JS CLI vs Go binary, same mock server and inputs.
diff: build
	ZAID_GO_BIN=$(CURDIR)/$(BINARY) node --test test/differential.mjs

fmt:
	gofmt -w $(GO_FILES)

vet:
	go vet $(GO_PKGS)

lint: vet
	@unformatted="$$(gofmt -l $(GO_FILES))"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run $(GO_PKGS)

check: lint test

tools:
	GOBIN=$(CURDIR)/$(BIN_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

clean:
	rm -f $(BINARY)
	go clean
