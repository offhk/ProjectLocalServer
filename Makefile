APP_NAME := myapp
DIST_DIR := dist
REMOTE   := ofp-aws
REMOTE_DIR := /home/ubuntu/temp

.PHONY: build scp

build:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $(DIST_DIR)/$(APP_NAME) -ldflags "-s -w" ./...

scp: build
	scp $(DIST_DIR)/$(APP_NAME) $(REMOTE):$(REMOTE_DIR)/
	ssh $(REMOTE) "chmod +x $(REMOTE_DIR)/$(APP_NAME) && $(REMOTE_DIR)/$(APP_NAME) --version || true"