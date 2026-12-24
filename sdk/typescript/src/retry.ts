import { setTimeout as sleep } from "node:timers/promises";

export const retryStatuses = new Set([429, 502, 503, 504]);

function repeatable(request: Request): boolean {
  if (request.headers.get("Accept")?.toLowerCase().includes("text/event-stream")) {
    return false;
  }
  return request.method === "GET" || Boolean(request.headers.get("Idempotency-Key"));
}

export async function fetchWithRetries(request: Request, maxRetries: number): Promise<Response> {
  const retries = repeatable(request) ? maxRetries : 0;
  let delay = 500;

  for (let attempt = 0; attempt < retries; attempt++) {
    const copy = request.clone();
    try {
      const response = await fetch(copy, { redirect: "error" });
      if (!retryStatuses.has(response.status)) return response;
      await response.body?.cancel();
    } catch (error) {
      if (request.signal.aborted || !(error instanceof TypeError)) throw error;
    }

    await sleep(delay, undefined, { signal: request.signal });
    delay = Math.min(2 * delay, 30_000);
  }
  return fetch(request, { redirect: "error" });
}
