.PHONY: build
build:
	go build

.PHONY: test
test:
	go test ./...

.PHONY: docker-build
docker-build:
	docker build -t rustwizard/ethstat-server -f build/ethstat/server/Dockerfile .
	docker build -t rustwizard/postgres:13 build/pg/

.PHONY: docker-push
docker-push:
	docker login
	docker push rustwizard/ethstat-server
	docker push rustwizard/postgres:13

.PHONY: docker-up
docker-up:
	docker compose up
