APP     := organizer
PKG     := ./cmd/organizer
LDFLAGS := -ldflags "-s -w"

.PHONY: build build-all run dry undo test vet tidy clean

# binary for this machine
build:
	go build -o bin/$(APP) $(PKG)

# binaries for Linux, Windows and Mac
build-all:
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP)-linux-amd64 $(PKG)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP)-windows-amd64.exe $(PKG)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP)-darwin-arm64 $(PKG)

# safe default: dry run on the testdata folder
run:
	go run $(PKG) --dir ./testdata --dry-run

# interactive: scan, pick a folder, preview only
dry:
	go run $(PKG) --dry-run

# undo the most recent run
undo:
	go run $(PKG) undo

test:
	go test -count=1 ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin