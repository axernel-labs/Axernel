import assert from "node:assert/strict";
import { Readable } from "node:stream";
import { test } from "node:test";
import { readRequestJson } from "./read-request.js";
import { InvalidRequest } from "./request.js";

test("reads a request split in the middle of a UTF-8 character", async () => {
    const bytes = Buffer.from('{"task":"café"}\n');
    const split = bytes.indexOf("é") + 1;
    const input = Readable.from([bytes.subarray(0, split), bytes.subarray(split)]);

    assert.deepEqual(await readRequestJson(input), { task: "café" });
});

test("rejects empty input, malformed JSON and multiple documents", async () => {
    for (const text of ["", "  \n", "{", "{}\n{}\n"]) {
        const input = Readable.from([Buffer.from(text)]);
        await assert.rejects(readRequestJson(input), InvalidRequest);
    }
});

test("rejects invalid UTF-8 inside a JSON string", async () => {
    const input = Readable.from([Buffer.from([0x22, 0xff, 0x22])]);

    await assert.rejects(readRequestJson(input), InvalidRequest);
});

test("accepts exactly 2 MiB and rejects the next byte", async () => {
    const bytes = Buffer.alloc(2 * 1024 * 1024, " ");
    bytes.write("{}");

    assert.deepEqual(await readRequestJson(Readable.from([bytes])), {});

    const oversized = Readable.from([bytes, Buffer.from("\n")]);
    await assert.rejects(readRequestJson(oversized), InvalidRequest);
});

test("keeps input errors separate from invalid requests", async () => {
    const input = new Readable({
        read() {
            this.destroy(new Error("pipe failed"));
        },
    });

    await assert.rejects(readRequestJson(input), /pipe failed/);
});
