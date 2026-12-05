PLUGIN_ID := dev.zouerami.channel-lock
VERSION := $(shell sed -n 's/^\t"version": "\(.*\)",/\1/p' plugin.json)
BUNDLE := dist/$(PLUGIN_ID)-$(VERSION).tar.gz
ARCHES := amd64 arm64

.PHONY: all check test build bundle

all: check test bundle

check:
	@test -z "$$(gofmt -l server)" || { gofmt -l server; exit 1; }
	go vet ./...

test:
	go test ./...

build:
	@for arch in $(ARCHES); do \
		echo "building linux/$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags="-s -w" \
			-o server/dist/plugin-linux-$$arch ./server || exit 1; \
	done

bundle: build
	@mkdir -p dist
	tar -czf $(BUNDLE) --transform 's,^,$(PLUGIN_ID)/,' \
		plugin.json LICENSE $(foreach arch,$(ARCHES),server/dist/plugin-linux-$(arch))
	@echo "created $(BUNDLE)"
