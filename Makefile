PHONY: AoC

GO_FILES := $(shell find . -type f -name '*.go')

AoC: $(GO_FILES)
	@go build -o $@ .

