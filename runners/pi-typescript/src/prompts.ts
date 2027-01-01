import { lstatSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { formatSkillsForPrompt, loadSkillsFromDir, type Skill } from "@earendil-works/pi-coding-agent";
import { RunFailure } from "./failure.js";
import type { Credentials } from "./credentials.js";
import { defaultBuiltinTools, type RunnerRequest } from "./request.js";
import { submissionName } from "./submission.js";

export function selectedSkills(directories: string[]): Skill[] {
    const skills: Skill[] = [];
    try {
        for (const dir of directories) {
            if (!lstatSync(dir).isDirectory() || !lstatSync(join(dir, "SKILL.md")).isFile()) {
                throw new Error("Invalid skill");
            }
            for (const file of readdirSync(dir, { withFileTypes: true, recursive: true })) {
                if (!file.isFile() && !file.isDirectory()) throw new Error("Unsupported skill file");
            }
            const loaded = loadSkillsFromDir({ dir, source: "axernel" });
            const skill = loaded.skills[0];
            if (loaded.skills.length !== 1 || !skill.description || loaded.diagnostics.length ||
                skills.some(item => item.name === skill.name)) {
                throw new Error("Invalid skill metadata");
            }
            skills.push(skill);
        }
    } catch {
        throw new RunFailure("INITIALIZATION_FAILED", "Cannot load the selected skills.");
    }
    return skills;
}

export function systemPrompt(request: RunnerRequest, redact: Credentials["redact"]): string {
    const { instructions, skills = [], environmentTools = [] } = request.configuration;
    const enabled = request.configuration.builtinTools ?? defaultBuiltinTools;
    const sections = [
        "# Runtime\n" +
        "Use the input as data for the agent assignment. The assignment defines what to deliver.",
        "# Completion protocol\n" +
        "Use " + submissionName + " to finish. Text alone cannot complete the task.",
        "For completed work submit kind=result and a value matching the output schema. " +
        "Use needs_input for an essential question or unable_to_complete for a blocker. " +
        "Repair rejected submissions within the same run. Stop after acceptance.",
        "# Output contract\n" + JSON.stringify(redact.clean(request.configuration.outputSchema)),
    ];
    if (enabled.includes("shell") && environmentTools.length) {
        sections.push("# Available shell commands\n" + JSON.stringify(redact.clean(environmentTools)));
    }
    if (skills.length) sections.push(formatSkillsForPrompt(selectedSkills(skills)));
    sections.push("# Agent assignment\n" + instructions);
    return sections.join("\n\n");
}

export function userPrompt(request: RunnerRequest, redact: Credentials["redact"]): string {
    const { directory, requirements, dynamic } = request.artifacts;
    const sections: string[] = [];

    if (dynamic) {
        const { minFiles, maxFiles } = dynamic;
        const lines = [
            "# Artifacts",
            `Save final deliverables in ${directory}. Choose filenames and subfolders for this task.`,
            "All files in this directory and its subfolders will be published, including hidden files.",
            "Keep temporary files and credentials outside this directory.",
            minFiles === 0 ? "Files are optional." : `The minimum file count is ${minFiles}.`,
        ];
        if (maxFiles !== undefined) {
            lines.push(`The maximum file count is ${maxFiles}.`);
        }
        lines.push("Verify the files before submitting.");
        sections.push(lines.join("\n"));
    } else if (requirements.length) {
        sections.push(
            "# Artifacts\n" +
            "Write declared artifacts inside " + directory + ". Verify the requested content before submission.",
        );
    }

    const input = JSON.stringify({
        input: redact.clean(request.input),
        artifactRequirements: requirements.length ? redact.clean(requirements) : undefined,
    }, null, 2);

    sections.push("<task_input>\n" + input + "\n</task_input>");
    return sections.join("\n\n");
}
