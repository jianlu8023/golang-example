# 设置使用bash执行
SHELL := /bin/bash

# VERSION:=$(shell git branch --show-current)-$(shell git describe --tags --always --dirty)
VERSION:=$(shell git rev-parse --abbrev-ref HEAD)-$(shell git describe --tags --always --dirty)
BUILDTIME=$(shell date +"%Y-%m-%d %H:%M:%S")

server:
	@mkdir -p bin
	@printf '*\n' > bin/.gitignore
	@go build -tags=jsoniter -trimpath -ldflags="-s -w -X 'github.com/jianlu8023/golang-example/version.Version=$(VERSION)'" -o bin/server.bin cmd/server/server.go
	@echo -e "version: ${VERSION}\ntime: ${BUILDTIME}" > bin/server.latest
	@echo "server done"
.PHONY: server

client:
	@mkdir -p bin
	@printf '*\n' > bin/.gitignore
	@go build -tags=jsoniter -trimpath -ldflags="-s -w -X 'github.com/jianlu8023/golang-example/version.Version=$(VERSION)'" -o bin/client.bin cmd/client/client.go
	@echo -e "version: ${VERSION}\ntime: ${BUILDTIME}" > bin/client.latest
	@echo "client done"
.PHONY: client

build: clean server client
.PHONY: build

clean:
	@rm -f bin/server.bin bin/client.bin bin/server.latest bin/client.latest
	@echo "clean done"
.PHONY: clean

IMAGE_VERSION:=v$(shell date +"%Y%m%d%H%M")
DOCKER_FILE:= Dockerfile
IMAGE_NAME:=golang-example/ubuntu2204/app:$(IMAGE_VERSION)

docker:
	@docker pull golang:1.22
	@docker pull ubuntu:22.04
	@docker buildx build --platform linux/amd64 --build-arg "VERSION=${VERSION}" -t "$(IMAGE_NAME)" .
	@docker rmi golang:1.22 ubuntu:22.04
	@docker builder prune -a -f
	@echo "IMAGE NAME: $(IMAGE_NAME)"
	@echo "docker done"
.PHONY: docker
