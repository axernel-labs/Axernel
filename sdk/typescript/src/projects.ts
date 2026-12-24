import type { Client } from "openapi-fetch";
import { Agents } from "./agents.js";
import type { paths } from "./api/types.js";
import type { Axernel, RequestOptions } from "./client.js";
import { Environments } from "./environments.js";
import { unwrap } from "./errors.js";
import { Files } from "./files.js";
import { findByName } from "./find.js";
import { paginate } from "./pagination.js";
import { Sessions } from "./sessions.js";

export class Project {
  readonly #agents: Agents;
  readonly #environments: Environments;
  readonly #files: Files;
  readonly #sessions: Sessions;

  constructor(
    api: Client<paths>,
    readonly id: string,
    organisation: Axernel["organisation"],
    readonly name = "",
  ) {
    this.#environments = new Environments(api, id);
    this.#agents = new Agents(api, id, organisation.models, this.#environments);
    this.#files = new Files(api, id);
    this.#sessions = new Sessions(api, id, this.#agents, organisation.computeProviders);
  }

  get agents(): Agents {
    return this.#agents;
  }

  get environments(): Environments {
    return this.#environments;
  }

  get files(): Files {
    return this.#files;
  }

  get sessions(): Sessions {
    return this.#sessions;
  }
}

export class Projects {
  constructor(
    private readonly api: Client<paths>,
    private readonly organisation: Axernel["organisation"],
    private readonly getOrganisationId: (options: RequestOptions) => Promise<string>,
  ) {}

  /** List the projects visible to this token, fetching each page on demand. */
  async *list(options: RequestOptions = {}): AsyncGenerator<Project> {
    const orgId = await this.getOrganisationId(options);
    const projects = paginate(async (query) => {
      const response = await this.api.GET("/api/v1/organisations/{orgId}/projects", {
        ...options,
        params: { path: { orgId }, query },
      });
      return unwrap(response);
    });

    for await (const { id, name } of projects) {
      yield new Project(this.api, id, this.organisation, name);
    }
  }

  /** Find the only project with this exact name. */
  find(name: string, options: RequestOptions = {}): Promise<Project> {
    return findByName(this.list(options), "project", name);
  }

  /** Find the project named Default. Fails if it was renamed. */
  default(options: RequestOptions = {}): Promise<Project> {
    return this.find("Default", options);
  }
}
