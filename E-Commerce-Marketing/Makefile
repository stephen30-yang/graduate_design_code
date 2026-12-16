# 默认目标：完整部署流程
.PHONY: all reload-nginx build-web build-cron start-cron job

all: reload-nginx build-web build-cron start-cron

reload-nginx:
	chmod +x script/reload_nginx.sh
	bash script/reload_nginx.sh

build-web:
	mkdir -p bin
	GOTOOLCHAIN=local go build -o bin/goweb .

build-cron:
	mkdir -p bin
	GOTOOLCHAIN=local go build -o bin/marketing-cli ./cmd

start-cron: build-cron
	bash script/cli.sh cron install

job: build-cron
	bash script/cli.sh job $(NAME) $(ARGS)
