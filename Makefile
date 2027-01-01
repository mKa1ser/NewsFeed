.PHONY: lint test run build

# Default target: compile the binary to bin/newsfeed.
build:
	go build -o bin/newsfeed .

# Needs golangci-lint v2, see https://golangci-lint.run/docs/welcome/install/.
# Settings are in .golangci.yml.
lint:
	golangci-lint run

test:
	go test ./...

# Reads sources.yaml and writes public/index.html.
run:
	go run .
