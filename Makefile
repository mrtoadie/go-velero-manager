BINARY  := velero-manager
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build fmt vet tidy install clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

fmt:
	gofmt -w .

vet:
	go vet ./...

tidy:
	go mod tidy

install: build
	install -Dm755 bin/$(BINARY) $(DESTDIR)/usr/bin/$(BINARY)

clean:
	rm -rf bin/
