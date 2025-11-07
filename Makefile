ROOT_DIR    = $(shell pwd)
DOCKER_NAME = "ylian_b2b"
SERVER_NAME = "ylian"
DOCKER_COMPOSE=./deploy/docker-compose.yml
NEED_CRON=true
VERSION := 1.0.0
VCS_REF := $(shell git rev-parse --short HEAD)
BUILD_DATE := $(shell date +'%Y-%m-%dT%H:%M:%S%z')
BUILT_IN_VAR_STR := $(shell echo '{"builtGit":"$(VCS_REF)","builtTime":"$(BUILD_DATE)","builtVersion":"$(VERSION)"}' | base64 -w 0)
#include .env
#export $(shell sed 's/=.*//' .env)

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

.PHONY: restart_cron
restart_cron:
	@docker compose -f $(DOCKER_COMPOSE) up -d $(SERVER_NAME)_cron --build --remove-orphans --detach --force-recreate

.PHONY: restart
restart: image
	$(if $(filter true,$(NEED_CRON)), $(MAKE) restart_cron, )
	@docker compose -f $(DOCKER_COMPOSE) up -d $(SERVER_NAME) --build --remove-orphans --detach --force-recreate

