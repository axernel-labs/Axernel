import { isUtf8 } from "node:buffer";
import { InvalidRequest, validateRequest, type RunnerRequest } from "./request.js";

const maxRequestBytes = 2 * 1024 * 1024;

export async function readRequest(
    input: AsyncIterable<Uint8Array> = process.stdin,
): Promise<RunnerRequest> {
    const value = await readRequestJson(input);
    return validateRequest(value);
}

export async function readRequestJson(
    input: AsyncIterable<Uint8Array> = process.stdin,
): Promise<unknown> {
    const chunks: Uint8Array[] = [];
    let size = 0;

    for await (const chunk of input) {
        size += chunk.byteLength;
        if (size > maxRequestBytes) {
            throw new InvalidRequest("Request exceeds 2 MiB");
        }
        chunks.push(chunk);
    }

    const bytes = Buffer.concat(chunks);
    if (!isUtf8(bytes)) {
        throw new InvalidRequest("Request is not valid UTF-8");
    }

    const text = bytes.toString("utf8");
    if (!text.trim()) {
        throw new InvalidRequest("Request is empty");
    }

    try {
        return JSON.parse(text);
    } catch {
        throw new InvalidRequest("Expected one JSON document");
    }
}
