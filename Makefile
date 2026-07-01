.PHONY: test coverage build

COVERAGE_MIN ?= 90

test:
	go test ./...

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@total=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	awk -v total="$$total" -v min="$(COVERAGE_MIN)" 'BEGIN { if (total + 0 < min + 0) { printf "coverage %.1f%% is below required %.1f%%\n", total, min; exit 1 } }'

build:
	go build -o bin/devbox ./cmd/devbox
