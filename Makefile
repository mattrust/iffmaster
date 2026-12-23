# Copyright (c) 2025 - 2027 Matthias Rustler
# Licensed under the MIT License - see LICENSE for details

.PHONY: all linux windows darwin wasm clean

SRC_DIR := cmd/iffmaster
RELEASE_DIR := release
ICON := icon.png

# C compiler for the Windows build. Zig brings its own Windows headers, with
# MinGW use: make windows WINDOWS_CC=x86_64-w64-mingw32-gcc
WINDOWS_CC ?= zig cc -target x86_64-windows-gnu

TARGETS := linux windows wasm

# the macOS build needs Apple's SDK, which is only available on macOS
ifeq ($(shell uname -s),Darwin)
TARGETS += darwin
endif

all: $(TARGETS)

linux:
	@echo "Building for Linux"
	mkdir -p $(RELEASE_DIR)
	cd $(RELEASE_DIR) && fyne package -os linux -src ../$(SRC_DIR) -name iffmaster-linux -icon $(ICON)

windows:
	@echo "Building for Windows"
	mkdir -p $(RELEASE_DIR)
	# zig ignores -mwindows, so the GUI subsystem must be set explicitly
	cd $(RELEASE_DIR) && GOARCH=amd64 CC="$(WINDOWS_CC)" CGO_LDFLAGS="-Wl,--subsystem,windows" \
		fyne package -os windows -src ../$(SRC_DIR) -name iffmaster-windows -icon $(ICON)
	# fyne leaves the Windows executable in the source directory
	mv $(SRC_DIR)/iffmaster-windows.exe $(RELEASE_DIR)/

darwin:
	@test "$$(uname -s)" = Darwin || { echo "The macOS version can only be built on macOS"; exit 1; }
	@echo "Building for Darwin"
	mkdir -p $(RELEASE_DIR)
	cd $(RELEASE_DIR) && fyne package -os darwin -src ../$(SRC_DIR) -name iffmaster-darwin -icon $(ICON)

wasm:
	@echo "Building for WebAssembly"
	mkdir -p $(RELEASE_DIR)
	cd $(RELEASE_DIR) && fyne package -os web -src ../$(SRC_DIR) -name iffmaster-wasm -icon $(ICON)

clean:
	@echo "Cleaning up"
	rm -rf $(RELEASE_DIR)