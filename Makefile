VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build test install clean

build:
	go build $(LDFLAGS) -o kalender .

test:
	go test ./... -race -cover

install:
	go install $(LDFLAGS) .

clean:
	rm -f kalender
