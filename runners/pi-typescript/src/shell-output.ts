import { randomUUID } from "node:crypto";
import { closeSync, mkdirSync, openSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { MCP_OUTPUT_MAX_BYTES } from "@earendil-works/pi-mcp";

// Each shell_job poll consumes one interval of output. Only redacted text reaches this buffer.
export class ShellOutput {
    private preview = "";
    private file?: string;
    private fd?: number;
    private failed = false;

    constructor(private directory: string) {}

    append(text: string) {
        if (!text) return;
        this.preview += text;
        const limit = MCP_OUTPUT_MAX_BYTES;
        if (this.fd === undefined && !this.failed && Buffer.byteLength(this.preview) <= limit) return;

        // Keep enough at each end for toolResult to apply the per-call preview budget.
        const data = this.fd === undefined ? this.preview : text;
        if (this.preview.length > 2 * limit) {
            this.preview = this.preview.slice(0, limit) + this.preview.slice(-limit);
        }
        if (this.failed) return;
        try {
            if (this.fd === undefined) {
                mkdirSync(this.directory, { recursive: true, mode: 0o700 });
                const path = join(this.directory, randomUUID() + ".txt");
                this.fd = openSync(path, "wx", 0o600);
                this.file = path;
            }
            // Pi's onData callback is synchronous. Finish this chunk before accepting another.
            writeFileSync(this.fd, data);
        } catch {
            this.failed = true;
            this.close();
        }
    }

    close() {
        if (this.fd === undefined) return;
        try {
            closeSync(this.fd);
        } catch {
            this.failed = true;
        }
        this.fd = undefined;
        if (this.failed && this.file) {
            try { rmSync(this.file); } catch { /* Never advertise a partial file. */ }
        }
    }

    read() {
        this.close();
        const details = this.failed ? { fullOutputError: true } : { fullOutputPath: this.file };
        return { text: this.preview, details };
    }
}
