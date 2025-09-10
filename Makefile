# Makefile for building Windows DLLs for mqtt dlls
# Usage examples:
#   make build                 # build for all default ARCHES
#   make build ARCHES="amd64"  # build only for amd64
#   make clean                 # remove out directory
#   make help                  # show help

# Configuration
OUTDIR := out
PKG    := ./
GOOS   := windows
# You can override from CLI: make build ARCHES="amd64 arm64"
ARCHES ?= amd64 386 arm arm64

# Default target
.DEFAULT_GOAL := build

.PHONY: help build clean $(ARCHES:%=build-%)

help:
	@echo Targets:
	@echo   build             Build Windows DLLs for ARCHES: $(ARCHES)
	@echo   clean             Remove $(OUTDIR) directory
	@echo Variables:
	@echo   ARCHES            Space-separated list of architectures. Default: "amd64 386 arm arm64"
	@echo Example:
	@echo   make build ARCHES=amd64

# Build all architectures listed in ARCHES
build: $(ARCHES:%=build-%)
	@echo Build completed for: $(ARCHES)

# Pattern rule to build for a specific architecture
build-%:
	@echo ==^> Building for $(GOOS)/$* ...
	@if not exist "$(OUTDIR)\$(GOOS)-$*" mkdir "$(OUTDIR)\$(GOOS)-$*"
	@set GOOS=$(GOOS) && set GOARCH=$* && set CGO_ENABLED=1 && go build -buildmode=c-shared -o "$(OUTDIR)\$(GOOS)-$*\mqttdll.dll" $(PKG)


# Clean output directory
clean:
	@echo Cleaning "$(OUTDIR)" ...
	@if exist "$(OUTDIR)" rmdir /S /Q "$(OUTDIR)"
	@echo Clean completed.
