SHELL := /bin/bash

DESTDIR ?=
PREFIX = /usr/local
BINDIR = $(PREFIX)/bin

INSTALL := install -m 0755
INSTALL_PROGRAM := $(INSTALL)

GO := go
GOOS := $(shell $(GO) env GOOS)
GOARCH := $(shell $(GO) env GOARCH)

default: all

.PHONY: all
all: asana

asana:
	CGO_ENABLED=0 $(GO) build -o $@ \
		-ldflags "-X github.com/mattt/asana-cli/internal.version=$(ASANA_CLI_VERSION) -w" \
		main.go

.PHONY: install
install: asana
	$(INSTALL_PROGRAM) -d $(DESTDIR)$(BINDIR)
	$(INSTALL_PROGRAM) asana $(DESTDIR)$(BINDIR)/asana

.PHONY: uninstall
uninstall:
	rm -f $(DESTDIR)$(BINDIR)/asana

.PHONY: clean
clean:
	$(GO) clean
	rm -f asana

.PHONY: test
test:
	$(GO) test -v ./...
