BINARY    := survey
SKILL     := survey
SKILL_DIR := $(HOME)/.agents/skills/$(SKILL)
GOBIN     ?= $(or $(shell go env GOBIN),$(shell go env GOPATH)/bin)

.PHONY: all build test install install-bin install-skill uninstall clean

all: test build

build:
	go build -o bin/$(BINARY) ./cmd/$(BINARY)

test:
	go vet ./...
	go test ./...

install: install-bin install-skill

install-bin:
	GOBIN=$(GOBIN) go install ./cmd/$(BINARY)
	@echo "installed $(GOBIN)/$(BINARY)"

install-skill:
	install -d $(SKILL_DIR)
	install -m 0644 skills/$(SKILL)/SKILL.md $(SKILL_DIR)/SKILL.md
	@echo "installed $(SKILL_DIR)/SKILL.md"

uninstall:
	rm -f $(GOBIN)/$(BINARY)
	rm -rf $(SKILL_DIR)

clean:
	rm -rf bin
