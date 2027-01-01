"""Construct and invoke a Strands harness agent without owning run outcomes."""

import json
from collections.abc import Callable, MutableMapping
from dataclasses import dataclass
from threading import Event

from strands import Agent
from strands.agent.agent_result import AgentResult
from strands.tools.executors import SequentialToolExecutor
from strands.types.tools import AgentTool
from strands.vended_plugins.context_injector import ContextInjector
from strands.vended_plugins.context_offloader import ContextOffloader
from strands.vended_plugins.skills import AgentSkills
from strands_harness import create_harness

from .agent_config import (
    build_builtin_plugins,
    build_builtin_tools,
    build_mcp_servers,
    build_model,
    credential_values,
    scrub_connection_credentials,
)
from .observer import HookObserver
from .protocol import DynamicArtifactPolicy, RunRequest
from .redaction import SecretRedactor
from .sessions import PreparedSession
from .step_budget import step_budget_notice
from .submission import SUBMISSION_TOOL_NAME, SubmissionMonitor, connect_submission_tool

OUTCOME_INSTRUCTIONS = "\n".join(
    [
        "Work toward the user's requested deliverable using the available context and tools. "
        "Resolve uncertainty yourself when you can.",
        "Before searching, identify the inputs needed for the requested deliverable and "
        "a concrete source for each: the request, supplied material, the working directory, "
        "or a task-relevant tool. Follow other leads only when the request or evidence "
        "points to them.",
        "If an essential caller-owned input has no concrete source, submit needs_input with "
        "the exact question. Searching filesystem roots, runner or session files, logs, "
        "and unrelated locations is not a way to discover unspecified caller input.",
        "Before submitting, judge completion against the entire requested deliverable, "
        "not the usefulness of intermediate findings. If the task asks you to inspect, "
        "change, build, or evaluate a target, explaining why that target is unavailable "
        "does not complete that work.",
        "- result: You produced the requested deliverable or fully answered the requested "
        "question. A negative finding counts only when establishing that fact itself "
        "fulfills the request.",
        "- needs_input: Essential information or a decision is missing, only the requester can "
        "supply it, and receiving it would let you continue. Submit precise questions when "
        "no task-relevant lead remains.",
        "- unable_to_complete: A required target, evidence, or capability is unavailable after "
        "reasonable task-relevant investigation, so you cannot produce the requested "
        "deliverable as specified. State the blocker and useful work completed; do not "
        "submit a result that merely describes why the work could not be done.",
        "Report only work and checks you actually performed.",
    ]
)


@dataclass(frozen=True)
class PreparedAgent:
    agent: Agent
    redactor: SecretRedactor
    submission_tool: AgentTool
    close: Callable[[], None]


def create_agent(
    request: RunRequest, environment: MutableMapping[str, str], session: PreparedSession
) -> PreparedAgent:
    """Resolve credentials before clearing connection keys from the tool environment."""

    secrets = credential_values(request, environment)
    model = build_model(request, environment)
    servers = build_mcp_servers(request, environment)
    scrub_connection_credentials(request, environment)
    submission = connect_submission_tool(request)
    try:
        agent = create_harness(
            model=model,
            instructions=build_agent_instructions(request),
            tools=[submission.tool],
            plugins=[
                ContextInjector(
                    step_budget_notice(request.limits.max_steps),
                    name="axernel:step-budget",
                    trigger="everyTurn",
                ),
                ContextOffloader(storage=session.storage, evict_after_cycles=None),
            ],
            mcp_servers=servers,
            builtin_tools=build_builtin_tools(request),
            builtin_plugins=build_builtin_plugins(request),
            background_tasks=False,
            memory=False,
            skills=(
                AgentSkills(skills=list(session.skills), strict=True) if session.skills else False
            ),
            session=False,
            session_manager=session.manager,
            storage=session.storage,
            agent_id=session.agent_id,
            caching=False,
            context_manager="auto",
            tool_executor=SequentialToolExecutor(),
            callback_handler=None,
        )
        if agent.tool_registry.registry.get(SUBMISSION_TOOL_NAME) is not submission.tool:
            raise ValueError("The registered submission tool is not the trusted Go MCP tool")
    except BaseException:
        submission.close()
        raise

    def close() -> None:
        try:
            agent.tool_registry.cleanup()
        finally:
            submission.close()

    return PreparedAgent(agent, SecretRedactor(secrets), submission.tool, close)


def build_agent_instructions(request: RunRequest) -> str:
    """Describe curated sandbox commands using their declared names and descriptions."""

    config = request.configuration
    parts = [config.instructions, OUTCOME_INSTRUCTIONS]

    if "shell" in config.builtin_tools and config.environment_tools:
        tools = [tool.model_dump(by_alias=True) for tool in config.environment_tools]
        parts.append(
            "The following commands are available in the sandbox image. Use them when relevant "
            "to the task.\n" + json.dumps(tools, ensure_ascii=False, indent=2)
        )
    return "\n\n".join(parts)


def invoke_agent(
    agent: Agent,
    prompt: str | None,
    max_steps: int,
    observer: HookObserver,
    submission: SubmissionMonitor | None = None,
    cancel_signal: Event | None = None,
) -> AgentResult:
    """Observe complete messages and tool calls while the SDK enforces the turn budget."""

    if submission is not None:
        submission.install(agent)
    # Acknowledge input only after the session manager has saved its message.
    agent.add_hook(observer.message_added, order=float("inf"))
    agent.add_hook(observer.before_tool_call, order=float("inf"))
    agent.add_hook(observer.after_tool_call, order=float("inf"))
    result = agent(prompt, limits={"turns": max_steps}, cancel_signal=cancel_signal)
    observer.assert_complete()
    return result


def _dynamic_artifact_instructions(directory: str, policy: DynamicArtifactPolicy) -> list[str]:
    lines = [
        f"Save final deliverables in {directory}. Choose filenames and subfolders for this task.",
        "All files in this directory and its subfolders will be published, including hidden files.",
        "Keep temporary files and credentials outside this directory.",
    ]
    if policy.min_files == 0:
        lines.append("Files are optional.")
    else:
        lines.append(f"The minimum file count is {policy.min_files}.")
    if policy.max_files is not None:
        lines.append(f"The maximum file count is {policy.max_files}.")
    lines.append("Verify the files before submitting.")
    return lines


def build_user_prompt(request: RunRequest) -> str:
    artifacts = request.artifacts
    task: dict[str, object] = {"input": request.input.model_dump(by_alias=True, exclude_none=True)}
    instructions = ["Complete the Axernel task below."]

    if artifacts.dynamic is not None:
        instructions.extend(_dynamic_artifact_instructions(artifacts.directory, artifacts.dynamic))
    elif artifacts.requirements:
        instructions.append(f"Write declared artifacts inside {artifacts.directory}.")
        task["artifactRequirements"] = [
            requirement.model_dump(by_alias=True, exclude_none=True)
            for requirement in artifacts.requirements
        ]

    has_artifacts = artifacts.dynamic is not None or bool(artifacts.requirements)
    repair = "the result or artifacts" if has_artifacts else "the result"
    return "\n".join(
        [
            *instructions,
            f"If the supervisor rejects a submission, repair {repair} and call "
            f"{SUBMISSION_TOOL_NAME} again in this turn.",
            f"Submit the outcome through {SUBMISSION_TOOL_NAME}: result, needs_input, "
            "or unable_to_complete. Only its accepted response completes the run.",
            "After acceptance, stop using tools.",
            "",
            json.dumps(task, ensure_ascii=False, indent=2),
        ]
    )
