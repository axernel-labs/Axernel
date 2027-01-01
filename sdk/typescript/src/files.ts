import { openAsBlob } from "node:fs";
import { open, rm } from "node:fs/promises";
import { basename } from "node:path";
import { MIMEType } from "node:util";
import type { Client } from "openapi-fetch";
import type { components, paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { unwrap } from "./errors.js";
import { ResourceOwner } from "./ownership.js";
import { paginate } from "./pagination.js";

type FileData = components["schemas"]["File"];

export type File = Readonly<FileData> & {
  readonly owner: typeof ResourceOwner.Project | typeof ResourceOwner.Organisation;
};

export interface UploadOptions extends RequestOptions {
  name?: string;
  mediaType?: string;
}

function file(data: FileData): File {
  return {
    ...data,
    owner: data.projectId ? ResourceOwner.Project : ResourceOwner.Organisation,
  };
}

export async function saveDownload(response: Response, path: string, options: RequestOptions): Promise<void> {
  const target = await open(path, "wx").catch(async (error) => {
    await response.body?.cancel();
    throw error;
  });
  try {
    if (response.body) await target.writeFile(response.body, options);
  } catch (error) {
    await rm(path, { force: true });
    throw error;
  } finally {
    await target.close();
  }
}

type GetOrganisationId = (options: RequestOptions) => Promise<string>;

export class Files {
  constructor(
    private readonly api: Client<paths>,
    private readonly owner: string | GetOrganisationId,
  ) {}

  private async scope(options: RequestOptions) {
    if (typeof this.owner === "string") return { projectId: this.owner };
    return { orgId: await this.owner(options) };
  }

  /** Upload a local path, or pass bytes or a Blob with a name. */
  upload(path: string, options?: UploadOptions): Promise<File>;
  upload(content: Uint8Array | Blob, options: UploadOptions & { name: string }): Promise<File>;
  async upload(source: string | Uint8Array | Blob, options: UploadOptions = {}): Promise<File> {
    const name = options.name ?? (typeof source === "string" ? basename(source) : "");
    if (!name.trim()) throw new TypeError("Provide a file name for the upload.");

    const blobType = source instanceof Blob ? source.type : "";
    const mediaType = options.mediaType ?? (blobType || "application/octet-stream");
    const type = new MIMEType(mediaType).toString();
    const content = typeof source === "string"
      ? await openAsBlob(source, { type })
      : new Blob([source], { type });

    const path = await this.scope(options);
    const request = {
      signal: options.signal ?? null,
      // The generated type represents a binary form field as a string.
      body: { file: name },
      bodySerializer({ file }: { file: string }) {
        const form = new FormData();
        form.set("file", content, file);
        return form;
      },
    };
    const result = path.projectId !== undefined
      ? await this.api.POST("/api/v1/projects/{projectId}/files", { ...request, params: { path } })
      : await this.api.POST("/api/v1/organisations/{orgId}/files", { ...request, params: { path } });
    return file(unwrap(result));
  }

  async get(fileId: string, options: RequestOptions = {}): Promise<File> {
    const path = { ...(await this.scope(options)), fileId };
    const result = path.projectId !== undefined
      ? await this.api.GET("/api/v1/projects/{projectId}/files/{fileId}", { ...options, params: { path } })
      : await this.api.GET("/api/v1/organisations/{orgId}/files/{fileId}", { ...options, params: { path } });
    return file(unwrap(result));
  }

  async *list(options: RequestOptions = {}): AsyncGenerator<File> {
    const path = await this.scope(options);
    const files = paginate(async (query) => {
      const result = path.projectId !== undefined
        ? await this.api.GET("/api/v1/projects/{projectId}/files", { ...options, params: { path, query } })
        : await this.api.GET("/api/v1/organisations/{orgId}/files", { ...options, params: { path, query } });
      return unwrap(result);
    });
    for await (const item of files) yield file(item);
  }

  private async content(fileId: string, options: RequestOptions): Promise<Response> {
    const path = { ...(await this.scope(options)), fileId };
    const request = { ...options, parseAs: "stream" as const };
    const result = path.projectId !== undefined
      ? await this.api.GET("/api/v1/projects/{projectId}/files/{fileId}/content", { ...request, params: { path } })
      : await this.api.GET("/api/v1/organisations/{orgId}/files/{fileId}/content", { ...request, params: { path } });
    unwrap(result);
    return result.response;
  }

  async download(fileId: string, options: RequestOptions = {}): Promise<Uint8Array> {
    const response = await this.content(fileId, options);
    return new Uint8Array(await response.arrayBuffer());
  }

  /** Stream the file to a new local path. */
  async downloadTo(fileId: string, path: string, options: RequestOptions = {}): Promise<void> {
    await saveDownload(await this.content(fileId, options), path, options);
  }
}

export class Artifact {
  readonly #api: Client<paths>;
  readonly #projectId: string;
  readonly id: string;
  readonly name: string;
  readonly relativePath: string;
  readonly sizeBytes: number;
  readonly mediaType: string | undefined;

  constructor(api: Client<paths>, projectId: string, data: components["schemas"]["RunArtifact"]) {
    this.#api = api;
    this.#projectId = projectId;
    this.id = data.artifactId;
    this.name = data.name;
    this.relativePath = data.relativePath;
    this.sizeBytes = data.sizeBytes;
    this.mediaType = data.mediaType;
  }

  private async content(options: RequestOptions): Promise<Response> {
    const result = await this.#api.GET("/api/v1/projects/{projectId}/artifacts/{artifactId}/content", {
      ...options,
      params: { path: { projectId: this.#projectId, artifactId: this.id } },
      parseAs: "stream",
    });
    unwrap(result);
    return result.response;
  }

  async download(options: RequestOptions = {}): Promise<Uint8Array> {
    const response = await this.content(options);
    return new Uint8Array(await response.arrayBuffer());
  }

  /** Stream the artifact to a new local path. */
  async downloadTo(path: string, options: RequestOptions = {}): Promise<void> {
    await saveDownload(await this.content(options), path, options);
  }
}
