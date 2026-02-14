BINARIES = skyrim-potions skyrim-potions-mcp skyrim-savereader

.PHONY: all clean test

all: $(BINARIES)

skyrim-potions: $(shell find . -name '*.go' -not -path './cmd/mcp/*' -not -path './cmd/savereader/*')
	go build -o $@ ./cmd/cli/

skyrim-potions-mcp: $(shell find . -name '*.go' -not -path './cmd/cli/*' -not -path './cmd/savereader/*')
	go build -o $@ ./cmd/mcp/

skyrim-savereader: $(shell find . -name '*.go' -not -path './cmd/cli/*' -not -path './cmd/mcp/*')
	go build -o $@ ./cmd/savereader/

test:
	go test ./...

clean:
	rm -f $(BINARIES)
