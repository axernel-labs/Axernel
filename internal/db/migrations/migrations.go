package migrations

import "github.com/go-gormigrate/gormigrate/v2"

// Keep migrations in execution order. Add new migrations at the end.
var MigrationList = []*gormigrate.Migration{
	createOrganisationsTable(),
	createProjectsTable(),
	createSecretsTable(),
	createModelProvidersTable(),
	createConfiguredModelsTable(),
	createUsersTable(),
	createOrganisationMembershipsTable(),
	createProjectMembershipsTable(),
}
