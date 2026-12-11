MAGE := $(CURDIR)/bin/mage

.PHONY: frontend mage serve migrate generate-supervisor-api generate-backend-api test-supervisor-integration lint-go fmt-go

frontend:
	corepack pnpm --dir frontend install --frozen-lockfile
	corepack pnpm --dir frontend --filter @axernel/web run generate:api
	corepack pnpm --dir frontend --filter @axernel/web exec vite build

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
