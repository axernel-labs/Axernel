import type { Client } from "openapi-fetch";
import type { components, paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { unwrap } from "./errors.js";
import { findByName } from "./find.js";
import { organisationResourceOwner, type OrganisationResourceOwner } from "./ownership.js";
import { paginate } from "./pagination.js";

export type ComputeProviderType = components["schemas"]["ComputeProviderType"];

export const ComputeProviderType = {
  Docker: "docker",
  Modal: "modal",
  OpenSandbox: "opensandbox",
} as const satisfies Record<string, ComputeProviderType>;

export interface ComputeProvider {
  readonly id: string;
  readonly name: string;
  readonly type: ComputeProviderType;
  readonly owner: OrganisationResourceOwner;
}

export class ComputeProviders {
  constructor(
    private readonly api: Client<paths>,
    private readonly getOrganisationId: (options: RequestOptions) => Promise<string>,
  ) {}

  /** List built-in compute providers and those owned by the organisation. */
  async *list(options: RequestOptions = {}): AsyncGenerator<ComputeProvider> {
    const orgId = await this.getOrganisationId(options);
    const providers = paginate(async (query) => {
      const result = await this.api.GET("/api/v1/organisations/{orgId}/compute-providers", {
        ...options,
        params: { path: { orgId }, query },
      });
      return unwrap(result);
    });

    for await (const provider of providers) {
      yield {
        id: provider.id,
        name: provider.name,
        type: provider.type,
        owner: organisationResourceOwner(provider.owner),
      };
    }
  }

  /** Find a compute provider by its exact name. Use list() to discover names. */
  find(name: string, options: RequestOptions = {}): Promise<ComputeProvider> {
    return findByName(this.list(options), "compute provider", name);
  }
}
