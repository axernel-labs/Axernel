DOCKER ?= docker
OPENAPI_GENERATOR_IMAGE := openapitools/openapi-generator-cli:v6.0.1

.PHONY: generate-supervisor-api
generate-supervisor-api:
	rm -rf apis/supervisor
	$(DOCKER) run --rm --user $$(id -u):$$(id -g) -v "$(CURDIR):/local:rw" $(OPENAPI_GENERATOR_IMAGE) generate \
		-i /local/supervisor/openapi.yaml -g go -o /local/apis/supervisor \
		--additional-properties=packageName=supervisor \
		--global-property=modelDocs=false,apiDocs=false,modelTests=false,apiTests=false
	gofmt -w apis/supervisor/*.go
	rm -rf apis/supervisor/api apis/supervisor/docs apis/supervisor/.openapi-generator
	rm -f apis/supervisor/go.mod apis/supervisor/go.sum apis/supervisor/README.md \
		apis/supervisor/git_push.sh apis/supervisor/.gitignore \
		apis/supervisor/.travis.yml apis/supervisor/.openapi-generator-ignore
