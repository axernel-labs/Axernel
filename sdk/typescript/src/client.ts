import createClient, { type Client } from "openapi-fetch";
import type { paths } from "./api/types.js";
import { ComputeProviders } from "./compute-providers.js";
import { unwrap } from "./errors.js";
import { Files } from "./files.js";
import { ModelProviders, Models } from "./models.js";
import { Project, Projects } from "./projects.js";
import { fetchWithRetries } from "./retry.js";

export interface AxernelOptions {
  baseUrl?: string;
  apiToken?: string;
  maxRetries?: number;
}

export type RequestOptions = { signal?: AbortSignal };

export interface CallerIdentity {
  readonly userId: string;
  readonly userName: string;
  readonly userEmail: string;
  readonly organisationId: string;
  readonly organisationName: string;
}

export class Axernel {
  readonly api: Client<paths>;
  readonly projects: Projects;
  readonly organisation: {
    readonly files: Files;
    readonly models: Models;
    readonly modelProviders: ModelProviders;
    readonly computeProviders: ComputeProviders;
  };
  private organisationId?: string;

  constructor(options: AxernelOptions = {}) {
    const baseUrl = (options.baseUrl ?? process.env.AXERNEL_URL)?.trim();
    const apiToken = (options.apiToken ?? process.env.AXERNEL_API_TOKEN)?.trim();

    const maxRetries = options.maxRetries ?? 2;
    if (!Number.isSafeInteger(maxRetries) || maxRetries < 0) {
      throw new RangeError("maxRetries must be a non-negative integer.");
    }

    if (!baseUrl) {
      throw new TypeError("Provide baseUrl or set AXERNEL_URL.");
    }

    if (!apiToken) {
      throw new TypeError("Provide apiToken or set AXERNEL_API_TOKEN.");
    }

    const url = new URL(baseUrl);

    if (url.protocol !== "https:" && url.protocol !== "http:") {
      throw new TypeError("Axernel requires an HTTP or HTTPS URL.");
    }

    if (url.username || url.password || url.search || url.hash) {
      throw new TypeError(
        "baseUrl cannot include credentials, a query or a fragment.",
      );
    }

    this.api = createClient<paths>({
      baseUrl: url.href,

      async fetch(request) {
        if (new URL(request.url).origin !== url.origin) {
          throw new TypeError(
            "Cannot send the Axernel token to another origin.",
          );
        }

        request.headers.set("Authorization", `Bearer ${apiToken}`);

        return fetchWithRetries(request, maxRetries);
      },
    });
    const getOrganisationId = (options: RequestOptions) => this.getOrganisationId(options);
    this.organisation = {
      files: new Files(this.api, getOrganisationId),
      models: new Models(this.api, getOrganisationId),
      modelProviders: new ModelProviders(this.api, getOrganisationId),
      computeProviders: new ComputeProviders(this.api, getOrganisationId),
    };
    this.projects = new Projects(this.api, this.organisation, getOrganisationId);
  }

  /** Select a project without a request. Its name is empty. */
  project(projectId: string): Project {
    return new Project(this.api, projectId, this.organisation);
  }

  /** Return the user and organisation the API token belongs to. */
  async callerIdentity(options: RequestOptions = {}): Promise<CallerIdentity> {
    const user = unwrap(await this.api.GET("/api/v1/users/current", options));
    const organisation = await this.fetchOrganisation(options);

    return {
      userId: user.id,
      userName: user.name,
      userEmail: user.email,
      organisationId: organisation.id,
      organisationName: organisation.name,
    };
  }

  private async fetchOrganisation(options: RequestOptions) {
    const memberships = unwrap(
      await this.api.GET("/api/v1/users/current/organisations", options),
    );

    const [membership] = memberships.items;

    if (!membership || memberships.items.length !== 1 || memberships.total !== 1) {
      throw new Error("Expected exactly one organisation for this API token.");
    }

    return membership.organisation;
  }

  private async getOrganisationId(options: RequestOptions = {}): Promise<string> {
    if (this.organisationId === undefined) {
      const organisation = await this.fetchOrganisation(options);
      this.organisationId = organisation.id;
    }

    return this.organisationId;
  }
}
