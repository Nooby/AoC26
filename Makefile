PHONY: AoC

GO_FILES := $(shell find . -type f -name '*.go')

lint: $(GO_FILES)
	@golangci-lint run ./...

AoC: $(GO_FILES)
	@go build -o $@ .

