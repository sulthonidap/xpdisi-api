
COMPOSE=docker-compose.yml
NAMESPACE=dev-xpdisi-api-${CI_PIPELINE_ID}

# Detect OS and architecture to determine the image architecture
IMAGE_TAG = :latest
uname_s := $(shell uname -s)
uname_m := $(shell uname -m)
DARWIN = Darwin
ifeq ($(uname_s), $(DARWIN))
    IMAGE_TAG = :darwin-$(uname_m)
endif

#include .env.development
#export $(shell sed 's/=.*//' .env.development)

.PHONY: destroy prep test-native cleanup migrate seed migrate-with-docker proto

dev:
	echo $$SERVICE_NAME
	GOWORK=off go run main.go

migrate:
	MIGRATE=true GOWORK=off go run main.go

build:
	GOWORK=off go build -o ./bin/etleapi

start:
	GIN_MODE=release ./bin/etleapi

pipeline_cleanup:
	docker ps
	docker network ls
	docker kill $$(docker ps | grep 'dev-xpdisi-api-' | cut -d ' ' -f 1); true
	docker rm $$(docker ps -qa ); true
	docker network rm $$(docker network ls | grep 'dev-xpdisi-api-' | cut -d ' ' -f 1); true
	docker ps
	docker network ls

migrate-with-docker:
	IMAGE_TAG=${IMAGE_TAG} docker compose --env-file .env.development -f ${COMPOSE} -p ${NAMESPACE} up --force-recreate migrate

prep:
	cp .env.example .env.development
	docker network create -d bridge ${NAMESPACE} ; true
	IMAGE_TAG=${IMAGE_TAG} docker compose --env-file .env.development -f ${COMPOSE} -p ${NAMESPACE} up -d --force-recreate mariadb
	docker run --network ${NAMESPACE} docker.io/herpiko/wait-for-it db:3306 -- echo "database is up"
	docker compose --env-file .env.development -f ${COMPOSE} -p ${NAMESPACE} up -d --force-recreate redis
	docker run --network ${NAMESPACE} docker.io/herpiko/wait-for-it redis:6379 -- echo "redis is up"
	docker ps
	make migrate
	make seed
	#docker compose --env-file .env.development -f ${COMPOSE} -p ${NAMESPACE} up -d --force-recreate xpdisi-websocket

ws: 
	docker compose --env-file .env -f ${COMPOSE} -p ${NAMESPACE} up -d --force-recreate xpdisi-websocket

seed:
	docker cp script/init.sh $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/init.sh
	docker cp script/init.sql $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/init.sql
	docker cp script/region.sql $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/region.sql
	docker cp script/villages1.sql $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/villages1.sql
	docker cp script/villages2.sql $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/villages2.sql
	docker cp script/villages3.sql $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1):/tmp/villages3.sql
	docker exec -i $$(docker ps | grep 'dev-xpdisi-api-' | grep 'mariadb' | cut -d ' ' -f 1) /tmp/init.sh

restore:
	docker cp script/restore.sh dev-mariadb-1:/tmp/restore.sh
	docker cp script/dump-xpdisiapi_db-202312021807.sql dev-mariadb-1:/tmp/dump.sql
	docker exec -ti dev-mariadb-1 /tmp/restore.sh
	make migrate

proto:
	protoc --go_out=plugins=grpc:handler/mail script/mail.proto

destroy:
	docker kill $$(docker ps -q) || true
	docker rm $$(docker ps -qa) || true
	docker network rm $$(docker network ls | grep 'dev' | cut -d ' ' -f 1) || true

test-native:
	GOWORK=off go test -failfast -v -p 1 -coverprofile cover.out -coverpkg=./... ./test

test-report:
	GOWORK=off go tool cover -html cover.out -o cover.html
	open cover.html

dbshell:
	docker exec -ti dev-xpdisi-api--mariadb-1 mysql -u etle --database etle -petlepassword

redis:
	docker compose --env-file .env.development -f ${COMPOSE} -p ${NAMESPACE} up -d --force-recreate redis
	docker run --network ${NAMESPACE} docker.io/herpiko/wait-for-it redis:6379 -- echo "redis is up"
	
