MAGE := $(CURDIR)/bin/mage

.PHONY: mage serve migrate generate-supervisor-api generate-backend-api test-supervisor-integration lint-go fmt-go

generate-supervisor-api: $(MAGE)
	"$(MAGE)" generate:supervisorAPI

generate-backend-api: $(MAGE)
	"$(MAGE)" generate:backendAPI

serve: $(MAGE)
	"$(MAGE)" serve

migrate: $(MAGE)
	"$(MAGE)" migrate

test-supervisor-integration: $(MAGE)
	"$(MAGE)" test:supervisorIntegration

lint-go: $(MAGE)
	"$(MAGE)" lint:go

fmt-go: $(MAGE)
	"$(MAGE)" format:go

mage: $(MAGE)

$(MAGE): go.mod go.sum
	GOBIN="$(CURDIR)/bin" go install github.com/magefile/mage
