.DEFAULT_GOAL=build

# Keeps make from getting confused if dir or file in proj has same name as target.
.PHONY:fmt vet build

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

build: vet
	go build

clean:
	go clean

run: build
	go run learning-go

test: build
	go test ./...
