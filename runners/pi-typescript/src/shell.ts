import { randomUUID } from "node:crypto";
import { StringDecoder } from "node:string_decoder";
import type { AgentTool } from "@earendil-works/pi-agent-core";
import { createLocalBashOperations } from "@earendil-works/pi-coding-agent";
import { bool, int, obj, opt, str } from "@earendil-works/pi-schema";
import type { Credentials } from "./credentials.js";
import { ShellOutput } from "./shell-output.js";

const parameters = obj({
    command: str({ minLength: 1 }),
    timeout: opt(int({ minimum: 1, maximum: 2147483, description: "Timeout in seconds, default 120." })),
    background: opt(bool({ description: "Return an ID after at most five seconds if still running." })),
});

const jobParameters = obj({
    id: str(),
    wait: opt(int({ minimum: 0, maximum: 30 })),
    stop: opt(bool()),
});

const bash = createLocalBashOperations();

class Job {
    private controller = new AbortController();
    private status = "running";
    private done: Promise<void>;
    private output: ShellOutput;

    constructor(
        command: string, cwd: string, env: NodeJS.ProcessEnv, timeout: number,
        redact: Credentials["redact"], private directory: string,
    ) {
        this.output = new ShellOutput(directory);
        const decode = new StringDecoder("utf8");
        const filter = redact.stream();
        // Wait for background children even when they redirect both output streams.
        const script = "trap 'wait' EXIT\n" + command;
        this.done = bash.exec(script, cwd, {
            env, timeout, signal: this.controller.signal,
            onData: chunk => this.output.append(filter(decode.write(chunk), false)),
        }).then(({ exitCode }) => {
            this.status = "exit " + exitCode;
        }, (error: unknown) => {
            if (this.controller.signal.aborted) this.status = "stopped";
            else if (error instanceof Error && error.message.startsWith("timeout:")) this.status = "timed out";
            else this.status = "could not start";
        }).finally(() => {
            this.output.append(filter(decode.end(), true));
            this.output.close();
        });
    }

    stop() {
        this.controller.abort();
        return this.done;
    }

    async read(wait?: number) {
        if (wait === undefined) await this.done;
        else if (wait > 0) {
            const deadline = AbortSignal.timeout(wait * 1000);
            await Promise.race([this.done, new Promise(resolve => deadline.onabort = resolve)]);
        }
        const output = this.output.read();
        this.output = new ShellOutput(this.directory);
        return { ...output, status: this.status };
    }
}

export class Shell {
    private jobs = new Map<string, Job>();

    constructor(
        private cwd: string, private env: NodeJS.ProcessEnv, private redact: Credentials["redact"],
        private directory: string,
    ) {}

    get outstandingJobIds(): string[] {
        return [...this.jobs.keys()];
    }

    async close() {
        await Promise.all([...this.jobs.values()].map(job => job.stop()));
        this.jobs.clear();
    }

    private async collect(id: string, wait?: number, stop = false) {
        const job = this.jobs.get(id);
        if (!job) throw new Error("Unknown job ID.");
        if (stop) await job.stop();
        const { status, text, details } = await job.read(wait);
        if (status !== "running") this.jobs.delete(id);
        const label = status === "running" ? "Running. Use shell_job with id " + id : status;
        const isError = !stop && status !== "running" && status !== "exit 0";
        return { content: [{ type: "text" as const, text: label + "\n" + text }], details, isError };
    }

    readonly command: AgentTool<typeof parameters> = {
        name: "shell", label: "Shell", parameters,
        description: "Run a command in the workspace. Large outputs include a log path. Use background for long jobs and collect with shell_job.",
        execute: async (_, args) => {
            if (args.background && this.jobs.size >= 3) throw new Error("Collect a job before starting another.");
            const id = randomUUID();
            const job = new Job(args.command, this.cwd, this.env, args.timeout ?? 120, this.redact, this.directory);
            this.jobs.set(id, job);
            return this.collect(id, args.background ? 5 : undefined);
        },
    };

    readonly control: AgentTool<typeof jobParameters> = {
        name: "shell_job", label: "Shell job", parameters: jobParameters,
        description: "Read new output since the last poll, wait up to 30 seconds, or stop a job.",
        execute: async (_, args) => this.collect(args.id, args.wait ?? 0, args.stop),
    };
}
