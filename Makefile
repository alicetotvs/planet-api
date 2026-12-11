.PHONY: build generate
build:
	go build -o planet-api ./cmd

generate:
	cd docs && oapi-codegen --config=server.cfg.yaml openapi.yaml
