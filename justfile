default: run

# Run the API server
run:
    go run -tags swag ./cmd/api

# Build the API binary
build:
    mkdir -p bin
    go build -tags swag -tags netgo -ldflags '-s -w' -o ./bin/api ./cmd/api

# Format source with gofmt (simplify)
fmt:
    gofmt -s -w .

swagger:
    swag init -g ./cmd/api/main.go

# Tidy module deps
tidy:
    go mod tidy

# Run tests (none yet, but keeps habit)
test:
    go test -json ./... | tparse

# Fetch latest data and write embedded JSON
sync:
    go run ./cmd/sync -out internal/data
