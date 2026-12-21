import assert from "node:assert/strict";
import { test } from "node:test";
import { validateToolArguments } from "@earendil-works/pi-ai";
import { remoteToolName, submissionParameters } from "./mcp.js";
import { submissionName } from "./submission.js";

test("declares the result type without coercing nested data or moving the root of local references", () => {
    const output = {
        type: "object",
        required: ["count", "name"],
        properties: { count: { type: "integer" }, name: { $ref: "#/$defs/text" } },
        $defs: { text: { type: "string" } },
    };
    const parameters = submissionParameters({
        type: "object",
        oneOf: [
            { type: "object", required: ["kind", "value"],
                properties: { kind: { type: "string", enum: ["result"] }, value: output } },
            { type: "object", required: ["kind", "reason"],
                properties: { kind: { type: "string", enum: ["unable_to_complete"] }, reason: { type: "string" } } },
        ],
    });
    assert.match(JSON.stringify(parameters.properties), /"value":\{"type":"object"/);
    const tool = { name: submissionName, description: "Submit", parameters };
    for (const count of [null, 3.8, 3, "4"]) {
        const args = { kind: "result", value: { count, name: "ok" } };
        const call = { type: "toolCall" as const, name: tool.name, id: "one", arguments: args };
        assert.deepEqual(validateToolArguments(tool, call), args);
    }
});

test("names a gateway tool without its registration, unless two connections offer the same tool", () => {
    const first = "axernel_oauth_" + "a".repeat(32) + "-get_latest_release";
    const second = "axernel_mcp_" + "b".repeat(24) + "-get_latest_release";
    const name = remoteToolName("axernel", first, new Set());
    assert.equal(name, "mcp__axernel__get_latest_release");
    const other = remoteToolName("axernel", second, new Set([name]));
    assert.notEqual(other, name);
    assert.ok(other.length <= 64);
});
