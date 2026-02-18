BINARY_NAME := gogent
DIST_DIR := dist
CMD_DIR := cmd/gogent

.PHONY: all build clean test

all: build

build:
	@mkdir -p $(DIST_DIR)
	go build -o $(DIST_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	cp .gogent.copy.yaml $(DIST_DIR)/.gogent.yaml
	cp mcp.json $(DIST_DIR)/mcp.json
	cp -r skills $(DIST_DIR)/skills

test:
	go test ./...

clean:
	rm -rf $(DIST_DIR)
