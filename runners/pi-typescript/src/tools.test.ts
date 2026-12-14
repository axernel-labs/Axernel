import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test, type TestContext } from "node:test";
import { redactor } from "./credentials.js";
import { selectedSkills } from "./prompts.js";
import { toolResult } from "./tools.js";

function workspace(t: TestContext) {
    const dir = mkdtempSync(join(tmpdir(), "pi-tools-"));
    t.after(() => rmSync(dir, { recursive: true, force: true }));
    return dir;
}

test("selected skills exclude workspace skills and reject symlinks", t => {
    const root = workspace(t);
    const dir = join(root, "review");
    mkdirSync(dir);
    writeFileSync(join(dir, "SKILL.md"), "---\nname: review\ndescription: Check a patch.\n---\nReview");
    assert.deepEqual(selectedSkills([]), []);
    assert.deepEqual(selectedSkills([dir]).map(skill => skill.name), ["review"]);
    symlinkSync(root, join(dir, "outside"));
    assert.throws(() => selectedSkills([dir]), /Cannot load/);
});

test("the searchable output and both ends of the preview are redacted", async t => {
    const dir = workspace(t);
    const text = "first secret" + "a".repeat(30000) + "secret last";
    const result = await toolResult({ content: [{ type: "text", text }], details: {} }, dir, redactor(["secret"]));
    const preview = result.content[0];
    assert.ok(preview.type === "text");
    assert.ok(preview.text.includes("first [REDACTED]"));
    assert.ok(preview.text.includes("[REDACTED] last"));
    const [file] = readdirSync(dir);
    assert.ok(preview.text.includes(file));
    assert.equal(readFileSync(join(dir, file), "utf8"), text.replaceAll("secret", "[REDACTED]"));
});

test("limits the combined output and keeps the preview when the log cannot be saved", async t => {
    const dir = workspace(t);
    const file = join(dir, "file");
    writeFileSync(file, "existing file");
    const content = Array.from({ length: 50 }, (_, i) => ({
        type: "text" as const, text: "block-" + i + " secret " + "a".repeat(8000),
    }));
    const result = await toolResult({ content, details: {} }, file, redactor(["secret"]));
    assert.ok(result.details.truncated);
    assert.equal(result.content.length, 1);
    const preview = result.content[0];
    assert.ok(preview.type === "text");
    assert.match(preview.text, /block-0 /);
    assert.match(preview.text, /block-49 /);
    assert.match(preview.text, /Could not save/);
    assert.doesNotMatch(preview.text, /secret/);
    assert.ok(preview.text.length < 22000);
});
