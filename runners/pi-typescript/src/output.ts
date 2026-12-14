import { requestFormats } from "./request.js";

export const maxRecordBytes = 1024 * 1024;
const maxTextBytes = 64 * 1024;

export type ToolStatus = "succeeded" | "failed";
export type WriteLine = (line: string) => void;

export function toolCall(toolCallId: string, toolName: string) {
    if (!requestFormats.nonBlank(toolCallId) || !requestFormats.nonBlank(toolName)) {
        throw new Error("Invalid tool call ID or name");
    }
    return { toolCallId, toolName };
}

export function boundedText(text: string, truncated = false) {
    if (Buffer.byteLength(text) <= maxTextBytes) {
        return { text, truncated };
    }
    const buffer = Buffer.alloc(maxTextBytes);
    const written = buffer.write(text);
    return { text: buffer.toString("utf8", 0, written), truncated: true };
}
