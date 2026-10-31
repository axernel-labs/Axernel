package migrations

import "github.com/go-gormigrate/gormigrate/v2"

var MigrationList = []*gormigrate.Migration{
	createOrganisationsTable(),
	createProjectsTable(),
	createSecretsTable(),
	createModelProvidersTable(),
	createConfiguredModelsTable(),
	createUsersTable(),
	createOrganisationMembershipsTable(),
	createProjectMembershipsTable(),
	createEnvironmentsTables(),
	allowEnvironmentWithoutCurrentVersion(),
	addEnvironmentNameUniqueness(),
	createAgentsTables(),
	createSessionsTable(),
	createComputeProvidersTable(),
	addComputeProviderDefault(),
	addSessionComputeProvider(),
	createComputeInstancesTable(),
	createImagePreloadsTable(),
	addComputeProviderPreloadImages(),
	addSessionCheckpointEnabled(),
	createRunsTable(),
	createArtifactsTable(),
	addArtifactStatus(),
	addModelProviderStatus(),
	createModelUsagePoliciesTable(),
	addPlatformModelProviderNameUniqueness(),
	addConfiguredModelNameUniqueness(),
	addComputeLifecycle(),
}
