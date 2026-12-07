.PHONY: build test stress
CONTAINER_CMD ?= $(shell command -v podman 2> /dev/null || echo docker)

prep-local:
	mkdir -p ${HOME}/.atrduck/data
	mkdir -p ${HOME}/.atrduck/archive
	mkdir -p ${HOME}/.atrduck/export
	mkdir -p ${HOME}/.atrduck/duck-home
	mkdir -p ${HOME}/.atrduck/duck-tmp

# Changes to go.mod should always happen locally, and undergo review.
# Never run `go mod tidy` as part of a build process.
build: prep-local
	cd src/api ; \
		go build \
		-o atrduck .

test:
	cd src/api ; go test -cover -coverprofile=coverage.out ./...

coverage: test
	cd src/api ; go tool cover -html=coverage.out

container-api: prep-local
	$(CONTAINER_CMD) build -t atrduck-api:latest -f Dockerfile --load .

container-e2e: prep-local
	$(CONTAINER_CMD) build -t atrduck-e2e:latest -f src/ops/containers/e2e/Dockerfile --load .

e2e: container-api container-e2e
	$(CONTAINER_CMD) compose \
	-f src/ops/containers/docker-compose-e2e.yaml \
	up \
	--abort-on-container-exit

e2e-noisy: container-api container-e2e
	$(CONTAINER_CMD) compose \
	-f src/ops/containers/docker-compose-e2e.yaml \
	up \
	--abort-on-container-exit

db: 
	$(CONTAINER_CMD) compose \
	-f src/ops/containers/docker-compose-db.yaml \
	up \
	--abort-on-container-exit


run: container-api
	$(CONTAINER_CMD) compose \
	-f src/ops/containers/docker-compose.yaml \
	up \
	--abort-on-container-exit
