export class NotFoundError extends Error {
  readonly name = "NotFoundError";
}

export class APIError extends Error {
  readonly name = "APIError";

  constructor(
    readonly status: number,
    readonly code: string | undefined,
    message: string,
  ) {
    super(message);
  }
}

export function unwrap<T>(
  result: { data: T; response: Response } | { error: unknown; response: Response },
): T {
  if ("data" in result) {
    return result.data;
  }

  const { error, response } = result;

  if (
    error &&
    typeof error === "object" &&
    "code" in error &&
    typeof error.code === "string" &&
    "message" in error &&
    typeof error.message === "string"
  ) {
    throw new APIError(response.status, error.code, error.message);
  }

  throw new APIError(response.status, undefined, `HTTP ${response.status}`);
}
