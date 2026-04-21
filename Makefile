.PHONY: test vet bench example

test:
	go test ./...

vet:
	go vet ./...

bench:
	go test -bench=. -benchmem -run=^$$ .

example:
	go run ./example
