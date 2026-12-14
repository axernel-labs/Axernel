import type { FailureCode } from "./events.js";

export class RunFailure extends Error {
    constructor(readonly code: FailureCode, message: string) {
        super(message);
    }
}
