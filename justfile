default: run

# Run the API server
run:
	go run ./cmd/api

# Build the API binary
build:
	mkdir -p bin
	go build -o ./bin/api ./cmd/api

# Format source with gofmt (simplify)
fmt:
	gofmt -s -w .

# Tidy module deps
tidy:
	go mod tidy

# Run tests (none yet, but keeps habit)
test:
	go test -json ./... | tparse

