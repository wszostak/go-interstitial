.PHONY: build docker

build:
	go build ./...

docker: Dockerfile
	docker build -t interstitial:latest .
