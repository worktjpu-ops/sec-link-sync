ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "ylian_tunnel_cli"
DOCKER_NAME = "ylian_tunnel_cli"
SERVER_NAME = "ylian_tunnel_cli"
DOCKER_COMPOSE=./../deploy_manager/docker-compose.yml
NEED_CRON=true
VERSION := 1.0.0
VCS_REF := $(shell git rev-parse --short HEAD)
BUILD_DATE := $(shell date +'%Y-%m-%dT%H:%M:%S%z')
BUILT_IN_VAR_STR := $(shell echo '{"builtGit":"$(VCS_REF)","builtTime":"$(BUILD_DATE)","builtVersion":"$(VERSION)"}' | base64 -w 0)
include .env
export $(shell sed 's/=.*//' .env)


# Build docker image.
.PHONY: image
image:
	@docker build -f $(ROOT_DIR)/manifest/docker/Dockerfile \
		--build-arg BUILD_DATE="$(BUILD_DATE)" \
        --build-arg VCS_REF="$(VCS_REF)" \
        --build-arg BUILD_VERSION="$(VERSION)" \
        --build-arg BUILT_IN_VAR_STR="$(BUILT_IN_VAR_STR)" \
		--build-arg DOCKER_NAME="$(DOCKER_NAME)" \
        -t $(DOCKER_NAME):latest $(ROOT_DIR)

.PHONY: image.push
image.push: image
	@docker save $(DOCKER_NAME):latest | ssh prod.yinglianai.cn 'docker load'

.PHONY: restart
restart: image
	@docker compose -f $(DOCKER_COMPOSE) up -d $(SERVER_NAME) --build --remove-orphans --detach --force-recreate

.PHONY: win
win:
	@rm -rf ./target/*
	@mkdir -p ./target/client/manifest/
	@mkdir -p ./target/client/resource/
	@cp -fa ./manifest/config ./target/client/manifest/
	@cp -fa ./resource/i18n ./target/client/resource/
	go build -ldflags="-w -s" -o ./target/client/df.exe ./win/main.go
	cd ./target/;tar -czvf client.tar.gz ./client/*;cd -

