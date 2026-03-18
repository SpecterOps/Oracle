VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

AGENT_PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64
OUT_DIR := dist

.PHONY: all proto build-cli build-agent test clean

all: build-cli build-agent

proto:
	buf generate

build-cli:
	go build $(LDFLAGS) -o $(OUT_DIR)/labctl ./cmd/labctl/

build-agent: $(addprefix build-agent-,$(subst /,-,$(AGENT_PLATFORMS)))

define AGENT_RULE
build-agent-$(subst /,-,$(1)):
	$(eval GOOS := $(word 1,$(subst /, ,$(1))))
	$(eval GOARCH := $(word 2,$(subst /, ,$(1))))
	$(eval EXT := $(if $(filter windows,$(GOOS)),.exe,))
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(LDFLAGS) -o $(OUT_DIR)/labagent-$(GOOS)-$(GOARCH)$(EXT) ./cmd/labagent/
endef

$(foreach p,$(AGENT_PLATFORMS),$(eval $(call AGENT_RULE,$(p))))

test:
	go test -v -race -count=1 ./...

clean:
	rm -rf $(OUT_DIR)
