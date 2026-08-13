APP := torrent

.PHONY: build test vet release snapshot

build:
	go build -o bin/$(APP) .

test:
	go test ./...

vet:
	go vet ./...

release:
	goreleaser release --clean

snapshot:
	goreleaser release --snapshot --clean
