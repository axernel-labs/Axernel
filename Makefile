MAGE := $(CURDIR)/bin/mage

.PHONY: mage generate-supervisor-api generate-backend-api test-supervisor-integration

generate-supervisor-api: $(MAGE)
	"$(MAGE)" generate:supervisorAPI

generate-backend-api: $(MAGE)
	"$(MAGE)" generate:backendAPI

test-supervisor-integration: $(MAGE)
	"$(MAGE)" test:supervisorIntegration

mage: $(MAGE)

$(MAGE): go.mod go.sum
	GOBIN="$(CURDIR)/bin" go install github.com/magefile/mage
