-include .env
export

IMG-NAME=gitpuller

help:
	@echo "make init          :   creates .env if missing and tidies Go modules"
	@echo "make build         :   builds the binary in Go"
	@echo "make run           :   runs the source code in Go"
	@echo "make docker-build  :   builds the docker image"
	@echo "make docker-run    :   runs the docker image"
	@echo "make docker-clean  :   stops and deletes both the container and image"

init:
	@test -f .env || cp .env.dist .env
	@cd src/ && go mod tidy

build:
	@cd src/ && go build -o ../bin/${IMG-NAME} .

run:
	@echo "Makefile MODE variable: $(MODE)"
	@echo "Environment MODE before running:" && env | grep -i MODE || true
	@cd src/ && go run .

docker-build:
	@docker build -t ${IMG-NAME} .

docker-run:
	@docker run --rm -e MODE -e PSEUDONAME -e PERSONAL_ACCESS_TOKEN \
		-p 127.0.0.1:3000:3000 -v "$(CURDIR)/assets":/app/assets ${IMG-NAME}

docker-clean:
	@docker stop $$(docker ps -q --filter "ancestor=${IMG-NAME}")
	@docker rm $$(docker ps -a -q --filter "ancestor=${IMG-NAME}")
	@docker rmi ${IMG-NAME}