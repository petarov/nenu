APPNAME = nenu
APPVER  = 0.10
MODPATH = github.com/petarov/nenu
LDFLAGS = -s -w -X '$(MODPATH)/config.VERSION=$(APPVER)'

GO ?= go
GOFILES = $(shell find . -name '*.go' -not -name '*_test.go')

.PHONY: all build dist clean
.NOTPARALLEL:

all: clean build dist

build: main.main

%.main: $(GOFILES) go.mod go.sum
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(BUILD_FLAGS) -trimpath -ldflags "$(LDFLAGS)" -o $(APPNAME)_linux_amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build $(BUILD_FLAGS) -trimpath -ldflags "$(LDFLAGS)" -o $(APPNAME)_linux_arm64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build $(BUILD_FLAGS) -trimpath -ldflags "$(LDFLAGS)" -o $(APPNAME)_darwin_amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build $(BUILD_FLAGS) -trimpath -ldflags "$(LDFLAGS)" -o $(APPNAME)_darwin_arm64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build $(BUILD_FLAGS) -trimpath -ldflags "$(LDFLAGS)" -o $(APPNAME)_windows_amd64.exe .

dist:
	@mkdir -p dist/
	@mv $(APPNAME)_* dist/
	@cp README.md config.yml.tpl LICENSE dist/
	@cp -R themes dist/

clean:
	@-rm -f $(APPNAME)_*
	@-rm -rf dist/
