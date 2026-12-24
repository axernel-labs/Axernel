import argparse
import sys

from pydantic import BaseModel

from axernel import (
    Agent,
    AgentParams,
    Axernel,
    MessageEvent,
    NotFoundError,
    Project,
    Run,
    RunPhase,
    SessionParams,
    ToolStartedEvent,
)


class Question(BaseModel):
    question: str


class Answer(BaseModel):
    answer: str


def find_or_create_agent(project: Project) -> Agent:
    name = "capital-finder-python"
    try:
        return project.agents.find(name)
    except NotFoundError:
        return project.agents.create(
            AgentParams(
                name=name,
                model="deepseek-v4.1-flash",
                environment="default",
                instructions="Answer briefly. Ask for clarification if the question is ambiguous.",
                input_schema=Question.model_json_schema(),
                output_schema=Answer.model_json_schema(),
                max_steps=10,
                timeout_minutes=5,
            )
        )


def watch(run: Run) -> Run:
    for event in run.events():
        match event:
            case ToolStartedEvent(name=name):
                print("Using", name)
            case MessageEvent(text=text):
                print(text)
    return run.wait()


def ask(run: Run) -> None:
    while True:
        finished = watch(run)
        if finished.has_output:
            print("Answer:", finished.output_as(Answer).answer)
            return
        if finished.needs_input:
            answers = {}
            for question in finished.needs_input.questions:
                answers[question.id] = input(f"{question.prompt}\n> ").strip()
            run = finished.reply(answers)
            continue
        if finished.unable:
            print("Unable to answer:", finished.unable.reason)
            return
        if finished.failure:
            raise SystemExit(f"{finished.failure.code}: {finished.failure.message}")
        if finished.phase == RunPhase.CANCELLED:
            raise SystemExit("Run cancelled.")
        raise SystemExit(f"Unexpected run phase: {finished.phase}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("question")
    args = parser.parse_args()

    with Axernel() as client:
        project = client.projects.default()
        agent = find_or_create_agent(project)
        session = project.sessions.create(SessionParams(agent_version_id=agent.current_version.id))
        try:
            run = session.runs.create(input=Question(question=args.question))
            ask(run)
        finally:
            try:
                session.close()
            except Exception as error:
                print(f"Could not close session {session.id}: {error}", file=sys.stderr)


if __name__ == "__main__":
    main()
