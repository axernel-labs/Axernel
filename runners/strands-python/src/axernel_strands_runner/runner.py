"""One process request, one Strands invocation, one supervisor-accepted outcome."""

import os

from strands.types.exceptions import SnapshotException

from .agent_config import credential_values, restore_tool_environment
from .agent_runtime import PreparedAgent, build_user_prompt, create_agent, invoke_agent
from .observer import HookObserver
from .protocol import FailureCode, RunRequest
from .sessions import (
    PreparedSession,
    SessionCompletionError,
    SessionPreparationError,
    complete_session,
    prepare_session,
)
from .submission import (
    Accepted,
    Missing,
    Rejected,
    SubmissionInitializationError,
    SubmissionMonitor,
    Unavailable,
)
from .transport import AuditOutputError, ProcessContext, RunOutcome


def _failed(session_id: str | None, code: FailureCode, message: str) -> RunOutcome:
    return {
        "status": "failed",
        "sessionId": session_id,
        "error": {"code": code, "message": message},
    }


def _cancelled(session_id: str | None) -> RunOutcome:
    return {"status": "cancelled", "sessionId": session_id, "reason": "Run was cancelled."}


def execute_run(request: RunRequest, context: ProcessContext) -> RunOutcome:
    session: PreparedSession | None = None
    prepared: PreparedAgent | None = None
    invocation_started = False
    try:
        restore_tool_environment(request, os.environ)
        credential_values(request, os.environ)
        if context.cancel_signal.is_set():
            return _cancelled(request.session_id)
        os.chdir(request.working_directory)
        session = prepare_session(request)
        context.session_ready(session.session_id, session.mode)
        if context.cancel_signal.is_set():
            return _cancelled(session.session_id)

        prepared = create_agent(request, os.environ, session)
        submission = SubmissionMonitor(prepared.submission_tool)
        observer = HookObserver(context, prepared.redactor)
        if request.resume_interrupted:
            # Agent creation has restored the existing snapshot.
            observer.execution_started()
        invocation_started = True
        result = invoke_agent(
            prepared.agent,
            None if request.resume_interrupted else build_user_prompt(request),
            request.limits.max_steps,
            observer,
            submission,
            context.cancel_signal,
        )
        if context.cancel_signal.is_set() or result.stop_reason == "cancelled":
            return _cancelled(session.session_id)

        submission_result = submission.result()
        if result.stop_reason == "limit_turns" and not isinstance(submission_result, Accepted):
            return _failed(
                session.session_id, "STEP_LIMIT_REACHED", "The agent reached its step limit."
            )

        match submission_result:
            case Missing():
                return _failed(
                    session.session_id,
                    "SUBMISSION_MISSING",
                    "The agent stopped without a submission.",
                )
            case Unavailable():
                return _failed(
                    session.session_id,
                    "SUBMISSION_UNAVAILABLE",
                    "The submission channel did not return trustworthy feedback.",
                )
            case Rejected():
                return _failed(
                    session.session_id,
                    "SUBMISSION_REJECTED",
                    "No submission was accepted by the supervisor.",
                )
            case Accepted(outcome=outcome):
                if context.cancel_signal.is_set():
                    return _cancelled(session.session_id)
                complete_session(session, prepared.agent, prepared.redactor)
                if context.cancel_signal.is_set():
                    return _cancelled(session.session_id)
                status = "completed" if outcome == "result" else outcome
                return {"status": status, "sessionId": session.session_id}
    except AuditOutputError:
        raise
    except SessionPreparationError as error:
        return _failed(context.session_id, error.code, str(error))
    except SessionCompletionError as error:
        return _failed(context.session_id, error.code, str(error))
    except SnapshotException:
        return _failed(
            context.session_id, "SESSION_CORRUPT", "Saved native session state is corrupt."
        )
    except SubmissionInitializationError:
        return _failed(
            context.session_id, "SUBMISSION_UNAVAILABLE", "Submission MCP is unavailable."
        )
    except Exception:
        if context.cancel_signal.is_set():
            return _cancelled(context.session_id)
        if invocation_started:
            return _failed(context.session_id, "MODEL_FAILED", "The model or agent loop failed.")
        return _failed(
            context.session_id,
            "INITIALIZATION_FAILED",
            "The runner could not initialize the agent.",
        )
    finally:
        if prepared is not None:
            try:
                prepared.close()
            except Exception:
                pass
