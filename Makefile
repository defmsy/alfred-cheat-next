# Build, test and package the Alfred workflow. macOS only (needs lipo and zip).

BIN      := cheat
# Written into the workflow's info.plist. The release workflow passes the tag.
VERSION  ?= 0.0.0
DIST     := dist
STAGE    := $(DIST)/workflow
WORKFLOW := $(DIST)/alfred-cheat-next.alfredworkflow

# Versions are pinned to match CI (.github/workflows/ci.yml). Keep them in sync.
GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK   := golang.org/x/vuln/cmd/govulncheck@v1.11.0
ACTIONLINT    := github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

.PHONY: all test vet lint vuln actionlint fuzz build package clean

all: vet test build

vet:
	go vet ./...

test:
	go test -race ./...

# Run every fuzz target for 30 seconds each. Seeds also run in `make test`.
fuzz:
	go test ./internal/sheet -run '^$$' -fuzz '^FuzzParse$$' -fuzztime 30s
	go test ./internal/match -run '^$$' -fuzz '^FuzzScore$$' -fuzztime 30s

lint:
	go run $(GOLANGCI_LINT) run ./...

vuln:
	go run $(GOVULNCHECK) ./...

actionlint:
	go run $(ACTIONLINT)

# Native binary for local runs: bin/cheat "tar"
build:
	go build -o bin/$(BIN) ./cmd/cheat

# Universal (arm64 + amd64) binary, plist and zip: the .alfredworkflow file.
package:
	rm -rf $(STAGE) $(WORKFLOW)
	mkdir -p $(STAGE)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -o $(DIST)/$(BIN)-arm64 ./cmd/cheat
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -o $(DIST)/$(BIN)-amd64 ./cmd/cheat
	lipo -create -output $(STAGE)/$(BIN) $(DIST)/$(BIN)-arm64 $(DIST)/$(BIN)-amd64
	rm $(DIST)/$(BIN)-arm64 $(DIST)/$(BIN)-amd64
	cp workflow/info.plist $(STAGE)/info.plist
	plutil -replace version -string $(VERSION) $(STAGE)/info.plist
	plutil -lint $(STAGE)/info.plist
	cd $(STAGE) && zip -qr ../alfred-cheat-next.alfredworkflow .
	@echo "built $(WORKFLOW)"

clean:
	rm -rf bin $(DIST)
