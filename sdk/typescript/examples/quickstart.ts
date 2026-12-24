import { createInterface } from "node:readline/promises";
import { stdin, stdout } from "node:process";
import { Axernel, EventType, NotFoundError, RunPhase, type Project, type Run } from "axernel";
import { z } from "zod";

const Question = z.object({ question: z.string() });
const Answer = z.object({ answer: z.string() });

async function findOrCreateAgent(project: Project) {
  const name = "capital-finder-typescript";
  try {
    return await project.agents.find(name);
  } catch (error) {
    if (!(error instanceof NotFoundError)) throw error;
  }

  return project.agents.create({
    name,
    model: "deepseek-v4.1-flash",
    environment: "default",
    instructions: "Answer briefly. Ask for clarification if the question is ambiguous.",
    inputSchema: z.toJSONSchema(Question),
    outputSchema: z.toJSONSchema(Answer),
    maxSteps: 10,
    timeoutMinutes: 5,
  });
}

async function watch(run: Run): Promise<Run> {
  for await (const event of run.events()) {
    switch (event.type) {
      case EventType.ToolStarted:
        console.log("Using", event.name);
        break;
      case EventType.Message:
        console.log(event.text);
        break;
    }
  }
  return run.wait();
}

async function ask(run: Run) {
  while (true) {
    const finished = await watch(run);
    if (finished.hasOutput) {
      console.log("Answer:", finished.outputAs(Answer).answer);
      return;
    }
    if (finished.needsInput) {
      const terminal = createInterface({ input: stdin, output: stdout });
      const answers: Record<string, string> = {};
      try {
        for (const question of finished.needsInput.questions) {
          answers[question.id] = (await terminal.question(`${question.prompt}\n> `)).trim();
        }
      } finally {
        terminal.close();
      }
      run = await finished.reply({ answers });
      continue;
    }
    if (finished.unable) {
      console.log("Unable to answer:", finished.unable.reason);
      return;
    }
    if (finished.failure) throw new Error(`${finished.failure.code}: ${finished.failure.message}`);
    if (finished.phase === RunPhase.Cancelled) throw new Error("Run cancelled.");
    throw new Error(`Unexpected run phase: ${finished.phase}`);
  }
}

async function main() {
  const question = process.argv[2];
  if (!question) throw new Error('Usage: quickstart.ts "your question"');

  const client = new Axernel();
  const project = await client.projects.default();
  const agent = await findOrCreateAgent(project);
  const session = await project.sessions.create({ agentVersionId: agent.currentVersion.id });
  try {
    const run = await session.runs.create({ input: Question.parse({ question }) });
    await ask(run);
  } finally {
    await session.close().catch((error) => {
      console.error(`Could not close session ${session.id}:`, error.message);
    });
  }
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
