import type { Client } from "openapi-fetch";
import type { paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { unwrap } from "./errors.js";
import { findByName } from "./find.js";
import { organisationResourceOwner, type OrganisationResourceOwner, ResourceOwner } from "./ownership.js";
import { paginate } from "./pagination.js";

export interface Model {
  readonly id: string;
  readonly name: string;
  readonly upstreamId: string;
  readonly providerId: string;
  readonly owner: OrganisationResourceOwner;
  readonly builtIn: boolean;
}

export class Models {
  constructor(
    private readonly api: Client<paths>,
    private readonly getOrganisationId: (options: RequestOptions) => Promise<string>,
  ) {}

  /** List built-in models and models owned by the organisation. */
  async *list(options: RequestOptions = {}): AsyncGenerator<Model> {
    const orgId = await this.getOrganisationId(options);
    const models = paginate(async (query) => {
      const result = await this.api.GET("/api/v1/organisations/{orgId}/configured-models", {
        ...options,
        params: { path: { orgId }, query },
      });
      return unwrap(result);
    });

    for await (const model of models) {
      yield {
        id: model.id,
        name: model.name,
        upstreamId: model.modelId,
        providerId: model.providerId,
        owner: organisationResourceOwner(model.owner),
        get builtIn() {
          return this.owner === ResourceOwner.Platform;
        },
      };
    }
  }

  /** Find the only model with this exact Axernel name. */
  find(name: string, options: RequestOptions = {}): Promise<Model> {
    return findByName(this.list(options), "model", name);
  }
}

export interface ModelProvider {
  readonly id: string;
  readonly name: string;
  readonly baseUrl: string;
  readonly owner: OrganisationResourceOwner;
}

export class ModelProviders {
  constructor(
    private readonly api: Client<paths>,
    private readonly getOrganisationId: (options: RequestOptions) => Promise<string>,
  ) {}

  /** List built-in model providers and those owned by the organisation. */
  async *list(options: RequestOptions = {}): AsyncGenerator<ModelProvider> {
    const orgId = await this.getOrganisationId(options);
    const providers = paginate(async (query) => {
      const result = await this.api.GET("/api/v1/organisations/{orgId}/model-providers", {
        ...options,
        params: { path: { orgId }, query },
      });
      return unwrap(result);
    });

    for await (const provider of providers) {
      yield {
        id: provider.id,
        name: provider.name,
        baseUrl: provider.baseUrl,
        owner: organisationResourceOwner(provider.owner),
      };
    }
  }

  /** Find the only model provider with this exact name. */
  find(name: string, options: RequestOptions = {}): Promise<ModelProvider> {
    return findByName(this.list(options), "model provider", name);
  }
}
