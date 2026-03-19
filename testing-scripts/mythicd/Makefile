.PHONY: build server cli proto clean

build: server cli

server:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/mythicd-server ./cmd/mythicd-server

cli:
	go build -o dist/mythicd-cli ./cmd/mythicd-cli

proto:
	protoc --proto_path=proto \
		--go_out=gen --go_opt=paths=source_relative \
		--go-grpc_out=gen --go-grpc_opt=paths=source_relative \
		mythicd/v1/mythicd.proto

all: proto cli server

clean:
	rm -rf bin/
