# Copyright (c) 2025 - 2027 Matthias Rustler
# Licensed under the MIT License - see LICENSE for details

.PHONY: all linux windows darwin wasm website version clean

SRC_DIR := cmd/iffmaster
RELEASE_DIR := release
ICON := icon.png

# version.go is the only place where the version is defined
VERSION := $(shell sed -n 's/^const Version = "\(.*\)"$$/\1/p' $(SRC_DIR)/version.go)
ifeq ($(VERSION),)
$(error No version found in $(SRC_DIR)/version.go)
endif

# "fyne package" writes an increased build number to FyneApp.toml, which can't
# be disabled. So the file is saved before and restored after packaging.
METADATA := $(SRC_DIR)/FyneApp.toml
SAVED_METADATA := $(RELEASE_DIR)/FyneApp.toml.orig
FYNE_PACKAGE := fyne package -src ../$(SRC_DIR) -icon $(ICON) -app-version $(VERSION)

# the targets share the source directory
.NOTPARALLEL:

# C compiler for the Windows build. Zig brings its own Windows headers, with
# MinGW use: make windows WINDOWS_CC=x86_64-w64-mingw32-gcc
WINDOWS_CC ?= zig cc -target x86_64-windows-gnu

# git remote and branch for the website, which is served by GitHub Pages
WEBSITE_REMOTE ?= origin
WEBSITE_BRANCH := gh-pages

TARGETS := linux windows wasm

# the macOS build needs Apple's SDK, which is only available on macOS
ifeq ($(shell uname -s),Darwin)
TARGETS += darwin
endif

all: $(TARGETS)

linux:
	@echo "Building for Linux"
	mkdir -p $(RELEASE_DIR)
	cp $(METADATA) $(SAVED_METADATA)
	cd $(RELEASE_DIR) && $(FYNE_PACKAGE) -os linux -name iffmaster-linux
	mv $(SAVED_METADATA) $(METADATA)

windows:
	@echo "Building for Windows"
	mkdir -p $(RELEASE_DIR)
	cp $(METADATA) $(SAVED_METADATA)
	# zig ignores -mwindows, so the GUI subsystem must be set explicitly
	cd $(RELEASE_DIR) && GOARCH=amd64 CC="$(WINDOWS_CC)" CGO_LDFLAGS="-Wl,--subsystem,windows" \
		$(FYNE_PACKAGE) -os windows -name iffmaster-windows
	mv $(SAVED_METADATA) $(METADATA)
	# fyne leaves the Windows executable in the source directory
	mv $(SRC_DIR)/iffmaster-windows.exe $(RELEASE_DIR)/

darwin:
	@test "$$(uname -s)" = Darwin || { echo "The macOS version can only be built on macOS"; exit 1; }
	@echo "Building for Darwin"
	mkdir -p $(RELEASE_DIR)
	cp $(METADATA) $(SAVED_METADATA)
	cd $(RELEASE_DIR) && $(FYNE_PACKAGE) -os darwin -name iffmaster-darwin
	mv $(SAVED_METADATA) $(METADATA)

wasm:
	@echo "Building for WebAssembly"
	mkdir -p $(RELEASE_DIR)
	cp $(METADATA) $(SAVED_METADATA)
	cd $(RELEASE_DIR) && $(FYNE_PACKAGE) -os web -name iffmaster-wasm
	mv $(SAVED_METADATA) $(METADATA)

# Builds the WebAssembly version and uploads it to the website. The branch is
# replaced by a single commit, so that old versions don't bloat the repository.
# A separate index file keeps the working directory and main untouched. The git
# variables are private, so that they do not affect the build of wasm.
website: private export GIT_DIR = $(CURDIR)/.git
website: private export GIT_WORK_TREE = $(CURDIR)/$(RELEASE_DIR)/wasm
website: private export GIT_INDEX_FILE = $(CURDIR)/$(RELEASE_DIR)/website.index
website: wasm
	@echo "Uploading website"
	touch $(RELEASE_DIR)/wasm/.nojekyll
	cd $(RELEASE_DIR)/wasm && git add --all --force .
	commit=$$(git commit-tree -m "Website v$(VERSION)" $$(git write-tree)) && \
		git push --force $(WEBSITE_REMOTE) $$commit:refs/heads/$(WEBSITE_BRANCH)

# prints the version, used by the release workflow
version:
	@echo $(VERSION)

clean:
	@echo "Cleaning up"
	rm -rf $(RELEASE_DIR)