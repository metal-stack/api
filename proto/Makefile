MAKEFLAGS += --no-print-directory
BUF_VERSION := 1.75.0

_buf:
	docker run --rm \
		--entrypoint sh \
		-v $(PWD)/..:/workspace \
		-w /workspace/proto \
		bufbuild/buf:$(BUF_VERSION) \
		-c "buf $(CMD) && chown -R $(shell id -u):$(shell id -g) /workspace"

.PHONY: protolint
protolint:
	@$(MAKE)	_buf	CMD="format -w"
	@$(MAKE)	_buf	CMD="lint -v"
	# @$(MAKE)	_buf	CMD="breaking --against 'https://github.com/metal-stack/api.git#branch=main,subdir=proto'"

.PHONY: protoc
protoc:
	@$(MAKE)	_buf	CMD="generate -v"
	@$(MAKE)	image

# buf image with source info (comments) for the MCP tool descriptions,
# embedded by go/client/mcpbridge.
.PHONY: image
image:
	@$(MAKE)	_buf	CMD="build -o ../go/client/mcpbridge/api.binpb"
