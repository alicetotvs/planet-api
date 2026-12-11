.PHONY: generate
generate:
	cd docs && oapi-codegen --config=server.cfg.yaml openapi.yaml
