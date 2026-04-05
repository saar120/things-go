BINARY=things
BUILD_DIR=./cmd/things

.PHONY: build test clean install

build:
	go build -o $(BINARY) $(BUILD_DIR)

test:
	go test ./...

test-integration:
	go test -tags integration ./...

clean:
	rm -f $(BINARY)

install: build
	mv $(BINARY) /usr/local/bin/
