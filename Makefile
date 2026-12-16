BIN := bin/chess-positions

.PHONY: build test vet clean

build:
	go build -o $(BIN) ./cmd/chess-positions

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin/