BIN        := fgss
PKG        := ./src/cmd/fgss
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Packagers override these; DESTDIR is the staging root.
DESTDIR    ?=
PREFIX     ?= /usr
BINDIR     ?= $(PREFIX)/bin
SYSCONFDIR ?= /etc
SCRIPTDIR  ?= $(SYSCONFDIR)/fgss/scripts
LOGDIR     ?= /var/log/fgss

GOFLAGS    ?= -trimpath -buildvcs=false
LDFLAGS    ?= -s -w -X github.com/StepanKomis/fgss/src/internal/version.Version=$(VERSION)

.PHONY: run install

run: ## Build and run with dev scripts: make run ARGS="version"
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) $(PKG)
	FGSS_SCRIPTS_DIR=$(CURDIR)/scripts ./$(BIN) $(ARGS)

install: ## Build and install binary + scripts (honours DESTDIR, PREFIX)
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) $(PKG)
	install -Dm755 $(BIN) $(DESTDIR)$(BINDIR)/$(BIN)
	install -d $(DESTDIR)$(SCRIPTDIR)
	install -m755 scripts/* $(DESTDIR)$(SCRIPTDIR)/
	install -d -m1777 $(DESTDIR)$(LOGDIR)
