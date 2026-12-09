.PHONY: test race vet build demo bench check

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

build:
	go build ./...

demo:
	go run ./cmd/demo

bench:
	go test ./lru ./lfu -bench . -benchmem

check: test race vet build
