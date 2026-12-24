MAGE := $(CURDIR)/bin/mage

.PHONY: frontend mage serve migrate generate-supervisor-api generate-backend-api generate-python-api generate-typescript-api test-supervisor-integration lint-go fmt-go

frontend:
	cd frontend && corepack pnpm install --frozen-lockfile
	cd frontend && corepack pnpm --filter @axernel/web run generate:api
	cd frontend && corepack pnpm --filter @axernel/web exec vite build

generate-supervisor-api: $(MAGE)
	"$(MAGE)" generate:supervisorAPI

generate-backend-api: $(MAGE)
	"$(MAGE)" generate:backendAPI

generate-python-api: $(MAGE)
	"$(MAGE)" generate:pythonAPI

generate-typescript-api: $(MAGE)
	"$(MAGE)" generate:typeScriptAPI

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
