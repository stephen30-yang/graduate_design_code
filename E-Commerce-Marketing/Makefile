# 默认目标：完整部署流程
.PHONY: all chmod-scripts reload-nginx build-web build-cron install-cron start-cron stop-cron uninstall-cron job

all: chmod-scripts reload-nginx build-web build-cron install-cron

chmod-scripts:
	chmod +x script/*.sh

reload-nginx: chmod-scripts
	bash script/reload_nginx.sh

build-web:
	mkdir -p bin
	GOTOOLCHAIN=local go build -o bin/goweb .

build-cron:
	mkdir -p bin
	GOTOOLCHAIN=local go build -o bin/marketing-cli ./cmd

install-cron: chmod-scripts build-cron
	bash script/cli.sh cron install

start-cron: chmod-scripts build-cron
	bash script/cli.sh cron start $(NAME)

stop-cron: chmod-scripts build-cron
	bash script/cli.sh cron stop $(NAME)

uninstall-cron: chmod-scripts build-cron
	bash script/cli.sh cron uninstall

job: chmod-scripts build-cron
	bash script/cli.sh job $(NAME) $(ARGS)
