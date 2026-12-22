# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/khuopio/lfmconnect/internal/version.Version=$(VERSION)
GOBUILD := CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)'

.PHONY: all build build-all test lint fmt check clean android android-core

all: check build

build: ## Build both programs for this computer into bin/
	$(GOBUILD) -o bin/ ./cmd/...

build-all: ## Build for x86-64 (Wyse, servers) and arm64 (Raspberry Pi) into dist/
	mkdir -p dist/linux-amd64 dist/linux-arm64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o dist/linux-amd64/ ./cmd/...
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o dist/linux-arm64/ ./cmd/...

test: ## Run all tests with the race detector
	go test -race ./...

lint: ## Run the linters
	golangci-lint run

fmt: ## Format the code
	golangci-lint fmt

check: lint test ## Everything to run before a pull request

# checklinkname=0 is needed by github.com/wlynxg/anet, which finds the phone's
# network addresses. Android 15 phones may use memory pages of 16 KB.
ANDROID_LDFLAGS := -s -w -checklinkname=0 -extldflags=-Wl,-z,max-page-size=16384

android-core: ## Build the shared core (phone/) as a library for the Android app
	mkdir -p android/app/libs
	go build -o bin/tools/ golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
	PATH="$(CURDIR)/bin/tools:$$PATH" gomobile bind -trimpath -target=android/arm64,android/arm,android/amd64 -androidapi 26 \
		-javapkg=io.github.khuopio.lfmconnect -ldflags '$(ANDROID_LDFLAGS)' -o android/app/libs/core.aar ./phone

android: android-core ## Build the Android app for testing; needs the Android SDK and NDK
	cd android && ./gradlew lintDebug assembleDebug
	mkdir -p dist
	cp android/app/build/outputs/apk/debug/app-debug.apk dist/lfmconnect-debug.apk

clean:
	rm -rf bin dist android/app/build android/app/libs
