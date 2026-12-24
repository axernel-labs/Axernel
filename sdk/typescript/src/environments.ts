import type { Client } from "openapi-fetch";
import type { paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { unwrap } from "./errors.js";
import { findByName } from "./find.js";
import { projectResourceOwner, type ProjectResourceOwner } from "./ownership.js";
import { paginate } from "./pagination.js";

export interface EnvironmentVersion {
  readonly id: string;
  readonly number: number;
  readonly image: string;
}

export interface Environment {
  readonly id: string;
  readonly name: string;
  readonly description: string;
  readonly owner: ProjectResourceOwner;
  readonly currentVersion: EnvironmentVersion;
}

export class Environments {
  constructor(
    private readonly api: Client<paths>,
    private readonly projectId: string,
  ) {}

  /** List built-in environments and those owned by the project. */
  async *list(options: RequestOptions = {}): AsyncGenerator<Environment> {
    const environments = paginate(async (query) => {
      const result = await this.api.GET("/api/v1/projects/{projectId}/environments", {
        ...options,
        params: { path: { projectId: this.projectId }, query },
      });
      return unwrap(result);
    });

    for await (const environment of environments) {
      const version = environment.currentVersion;
      yield {
        id: environment.id,
        name: environment.name,
        description: environment.description,
        owner: projectResourceOwner(environment.owner),
        currentVersion: {
          id: version.id,
          number: version.version,
          image: version.spec.image,
        },
      };
    }
  }

  /** Find an environment by its exact name. Use list() to discover names. */
  find(name: string, options: RequestOptions = {}): Promise<Environment> {
    return findByName(this.list(options), "environment", name);
  }
}
