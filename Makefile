BINARY_NAME=s3-proxy
DOCKER_IMAGE=ericsson/s3-proxy

.PHONY: all build test clean docker-build

all: build test

build:
	go build -o $(BINARY_NAME) ./cmd/proxy/main.go

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)

docker-build:
	docker build -t $(DOCKER_IMAGE):latest .

deploy-local:
	helm upgrade --install s3-proxy ./deployments/helm/s3-proxy --set image.tag=latest

tidy:
	go mod tidy
