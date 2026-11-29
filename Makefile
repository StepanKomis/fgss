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
SHAREDIR   ?= $(PREFIX)/share
COMPDIR    := src/internal/completion/scripts
CONFFILE   := src/internal/config/fgss.conf

GOFLAGS    ?= -trimpath -buildvcs=false
GO_LDFLAGS ?= -s -w -X github.com/StepanKomis/fgss/src/internal/version.Version=$(VERSION)

.PHONY: run install

run: ## Build and run with dev scripts: make run ARGS="version"
	go build $(GOFLAGS) -ldflags "$(GO_LDFLAGS)" -o $(BIN) $(PKG)
	FGSS_SCRIPTS_DIR=$(CURDIR)/scripts ./$(BIN) $(ARGS)

install: ## Build and install binary, scripts, example config and shell completions (honours DESTDIR, PREFIX)
	go build $(GOFLAGS) -ldflags "$(GO_LDFLAGS)" -o $(BIN) $(PKG)
	install -Dm755 $(BIN) $(DESTDIR)$(BINDIR)/$(BIN)
	install -d $(DESTDIR)$(SCRIPTDIR)
	install -m755 scripts/* $(DESTDIR)$(SCRIPTDIR)/
	install -Dm644 $(CONFFILE) $(DESTDIR)$(SYSCONFDIR)/fgss/fgss.conf
	install -d -m1777 $(DESTDIR)$(LOGDIR)
	install -Dm644 $(COMPDIR)/fgss.bash $(DESTDIR)$(SHAREDIR)/bash-completion/completions/$(BIN)
	install -Dm644 $(COMPDIR)/_fgss $(DESTDIR)$(SHAREDIR)/zsh/site-functions/_$(BIN)
	install -Dm644 $(COMPDIR)/fgss.fish $(DESTDIR)$(SHAREDIR)/fish/vendor_completions.d/$(BIN).fish
