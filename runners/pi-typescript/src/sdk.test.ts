import assert from "node:assert/strict";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { tmpdir } from "node:os";
import { SessionManager } from "@earendil-works/pi-coding-agent";
import { AuditWriter } from "./audit.js";
import { EventWriter } from "./events.js";
import { observe } from "./observer.js";
import { toolResult } from "./tools.js";
import { Shell } from "./shell.js";
import { modelMessages } from "./context.js";
import { redactor } from "./credentials.js";

test("shell reads keep incomplete credentials private until the next poll", () => {
    const redact = redactor(["sample-key", "sample-key-long"]);
    const first = redact.stream();
    const second = redact.stream();
    assert.equal(first("progress sample-", false), "progress ");
    assert.equal(second("separate output", false), "separate output");
    assert.equal(first("", false), "");
    assert.equal(first("key-", false), "");
    assert.equal(first("long done", true), "[REDACTED] done");
    assert.equal(second("sample-", true), "sample-");
});

test("a secret split at any character is redacted once", () => {
    const secret = "a🔒bcd-a";
    for (let i = 0; i <= secret.length; i++) {
        const read = redactor([secret]).stream();
        const start = read("before " + secret.slice(0, i), false);
        assert.equal(start + read(secret.slice(i) + " after", true), "before [REDACTED] after");
    }
});

test("JSON-escaped credentials stay private across output chunks", () => {
    const secret = 'a"quoted"\nvalue';
    const encoded = JSON.stringify(secret);
    const redact = redactor([secret]);
    assert.equal(redact.text(encoded), '"[REDACTED]"');
    for (let i = 0; i <= encoded.length; i++) {
        const append = redact.stream();
        assert.equal(append(encoded.slice(0, i), false) + append(encoded.slice(i), true), '"[REDACTED]"');
    }
});

test("background output is redacted before preview, audit and persistence", async t => {
    const dir = mkdtempSync(join(tmpdir(), "pi-poll-"));
    const logs = join(dir, "logs");
    const redact = redactor(["sample-log-marker"]);
    const shell = new Shell(dir, { PATH: process.env.PATH }, redact, logs);
    t.after(async () => {
        await shell.close();
        rmSync(dir, { recursive: true, force: true });
    });
    const first = await shell.command.execute("one", {
        command: 'printf "ready sample-"; until test -f proceed; do sleep 0.1; done; printf "log-marker\\n%30000s" end',
        background: true,
    });
    const block = first.content[0];
    assert.ok(block.type === "text");
    assert.match(block.text, /\nready $/);
    const id = block.text.split("\n")[0].split(" ").at(-1)!;
    writeFileSync(join(dir, "proceed"), "");
    const last = await shell.control.execute("two", { id, wait: 5 });
    const result = await toolResult(last, logs, redact);
    assert.equal(readdirSync(logs).length, 1);
    const session = SessionManager.create(dir, join(dir, "session"));
    session.appendMessage({ role: "user", content: "test", timestamp: 0 });
    const audit: string[] = [];
    const events = new EventWriter("test", 1, () => {});
    const writer = new AuditWriter("test", 1, line => audit.push(line));
    const save = observe(session, events, writer, { redact, servers: [], modelKey: "test", toolEnv: {} });
    const call = { toolCallId: "two", toolName: "shell_job", isError: false };
    await save({ type: "tool_execution_end", ...call, result });
    await save({ type: "message_end", message: { role: "toolResult", ...call, ...result, timestamp: 1 } });
    for (const text of [
        JSON.stringify(last), JSON.stringify(result), audit.join(""),
        readFileSync(session.getSessionFile()!, "utf8"), readFileSync(join(logs, readdirSync(logs)[0]), "utf8"),
    ]) {
        assert.doesNotMatch(text, /sample-|log-marker/);
        assert.match(text, /\[REDACTED\]/);
    }
});

test("Pi Bash keeps a large failed command's redacted log and exit status", async t => {
    const dir = mkdtempSync(join(tmpdir(), "pi-log-"));
    const logs = join(dir, "logs");
    const redact = redactor(["private-value"]);
    const shell = new Shell(dir, { PATH: process.env.PATH }, redact, logs);
    t.after(() => rmSync(dir, { recursive: true, force: true }));
    const raw = await shell.command.execute("build", {
        command: "printf 'first private-value\\n%01000000d\\nlast private-value' 1 >&2; exit 7",
    });
    assert.equal(raw.isError, true);
    assert.ok(JSON.stringify(raw).length < 50000);
    const result = await toolResult(raw, logs, redact, 4096);
    const block = result.content[0];
    assert.ok(block.type === "text");
    assert.ok(result.details.truncated);
    assert.ok(Buffer.byteLength(block.text) <= 4096);
    assert.match(block.text, /exit 7\nfirst \[REDACTED\]/);
    assert.match(block.text, /last \[REDACTED\]/);
    const files = readdirSync(logs);
    assert.equal(files.length, 1);
    assert.ok(block.text.includes(files[0]));
    const saved = readFileSync(join(logs, files[0]), "utf8");
    assert.equal(saved, "first [REDACTED]\n" + "0".repeat(999999) + "1\nlast [REDACTED]");
});

test("unwritable logs preserve the command's status and both ends of its output", async t => {
    const dir = mkdtempSync(join(tmpdir(), "pi-log-"));
    t.after(() => rmSync(dir, { recursive: true, force: true }));
    const logs = join(dir, "blocked");
    writeFileSync(logs, "existing file");
    const redact = redactor([]);
    const shell = new Shell(dir, { PATH: process.env.PATH }, redact, logs);
    const raw = await shell.command.execute("build", { command: "printf 'first\\n%060000d\\nlast' 1" });
    assert.ok(!raw.isError);
    const result = await toolResult(raw, logs, redact);
    assert.match(JSON.stringify(result.content), /first.*Could not save.*last/);
    assert.equal(readFileSync(logs, "utf8"), "existing file");
});

test("a background job returns an ID, reads incrementally and stops on request", async t => {
    const shell = new Shell(tmpdir(), { PATH: process.env.PATH }, redactor([]), tmpdir());
    t.after(() => shell.close());
    const result = await shell.command.execute("one", {
        command: "printf started; exec sleep 30", background: true,
    });
    const block = result.content[0];
    assert.ok(block.type === "text");
    assert.match(block.text, /\nstarted$/);
    const id = block.text.split("\n")[0].split(" ").at(-1)!;
    const poll = await shell.control.execute("two", { id });
    assert.doesNotMatch(JSON.stringify(poll.content), /started/);
    assert.deepEqual(shell.outstandingJobIds, [id]);
    const stopped = await shell.control.execute("three", { id, stop: true });
    assert.match(JSON.stringify(stopped.content), /stopped/);
    assert.deepEqual(shell.outstandingJobIds, []);
    await assert.rejects(shell.control.execute("four", { id }), /Unknown job ID/);
});

test("shell enforces timeouts and closes outstanding jobs", async () => {
    const shell = new Shell(tmpdir(), { PATH: process.env.PATH }, redactor([]), tmpdir());
    const slow = await shell.command.execute("slow", { command: "exec sleep 60", timeout: 1 });
    assert.equal(slow.isError, true);
    assert.match(JSON.stringify(slow.content), /timed out/);
    const command = shell.command.execute("pending", { command: "exec sleep 60" });
    await shell.close();
    const stopped = await command;
    assert.equal(stopped.isError, true);
    assert.match(JSON.stringify(stopped.content), /stopped/);
    assert.deepEqual(shell.outstandingJobIds, []);
});

test("a timeout stops nested processes without stopping other jobs", async t => {
    const dir = mkdtempSync(join(tmpdir(), "pi-timeout-"));
    const shell = new Shell(dir, { PATH: process.env.PATH }, redactor([]), dir);
    t.after(async () => {
        await shell.close();
        rmSync(dir, { recursive: true, force: true });
    });

    const slow = shell.command.execute("slow", {
        command: `sh -c '(touch started; sleep 2; touch late) & wait'`,
        timeout: 1,
    });

    const other = shell.command.execute("other", {
        command: "sleep 3; touch completed",
    });

    assert.match(JSON.stringify((await slow).content), /timed out/);
    await other;

    assert.ok(existsSync(join(dir, "started")));
    assert.ok(!existsSync(join(dir, "late")));
    assert.ok(existsSync(join(dir, "completed")));
});

test("budget reminders stay out of history and leave the system prompt unchanged", () => {
    const user = { role: "user" as const, content: "hello", timestamp: 0 };
    const deadlineAt = new Date(Date.now() + 10000).toISOString();
    const messages = modelMessages([{ role: "system", content: "prompt", timestamp: 0 }, user], 0, deadlineAt);
    assert.equal(messages[0].content, "prompt");
    assert.match(JSON.stringify(messages[1]), /response: 0.*Time left: \d+ seconds/);
    assert.equal(user.content, "hello");
});

test("a shell timeout releases pipes inherited by background children", async () => {
    const shell = new Shell(tmpdir(), { PATH: process.env.PATH }, redactor([]), tmpdir());
    const start = Date.now();
    const timeout = await shell.command.execute("one", { command: "sleep 4 &", timeout: 1 });
    assert.match(JSON.stringify(timeout.content), /timed out/);
    assert.ok(Date.now() - start < 3000);
    const failed = await shell.command.execute("two", { command: "exit 7" });
    assert.equal(failed.isError, true);
    assert.match(JSON.stringify(failed.content), /exit 7/);
});
