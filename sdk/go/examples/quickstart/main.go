// Quickstart asks an agent a question and handles every way a run can end.
//
//	go run ./sdk/go/examples/quickstart "What is the capital of Australia?"
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	axernel "github.com/axernel-labs/axernel/sdk/go"
)

const agentName = "capital-finder-go"

type Question struct {
	Question string `json:"question"`
}

type Answer struct {
	Answer string `json:"answer" jsonschema:"the answer in one sentence"`
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal(`usage: quickstart "your question"`)
	}
	if err := askAgent(context.Background(), os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func askAgent(ctx context.Context, question string) error {
	client, err := axernel.NewClientFromEnv()
	if err != nil {
		return err
	}
	project, err := client.Projects.Default(ctx)
	if err != nil {
		return err
	}

	agent, err := findOrCreateAgent(ctx, project)
	if err != nil {
		return err
	}

	session, err := project.Sessions.Create(ctx, axernel.SessionParams{AgentID: agent.ID})
	if err != nil {
		return err
	}
	defer func() { _, _ = session.Close(ctx) }()

	run, err := session.Runs.Create(ctx, axernel.RunParams{Input: Question{Question: question}})
	if err != nil {
		return err
	}

	for {
		run, err = watch(ctx, run)
		if err != nil {
			return err
		}

		switch {
		case run.Result != nil:
			var answer Answer
			if err := run.Decode(&answer); err != nil {
				return err
			}
			fmt.Println("Answer:", answer.Answer)
			return nil

		case run.NeedsInput != nil:
			answers, err := askUser(run.NeedsInput.Questions)
			if err != nil {
				return err
			}
			// The reply starts a new run in the same session, which continues the task.
			run, err = run.Reply(ctx, axernel.ReplyParams{Answers: answers})
			if err != nil {
				return err
			}

		case run.Unable != nil:
			fmt.Println("The agent could not answer:", run.Unable.Reason)
			return nil

		case run.Failure != nil:
			return fmt.Errorf("the run failed: %s: %s", run.Failure.Code, run.Failure.Message)

		case run.Phase == axernel.RunCancelled:
			return errors.New("the run was cancelled")

		default:
			return fmt.Errorf("the run ended as %s", run.Phase)
		}
	}
}

func findOrCreateAgent(ctx context.Context, project *axernel.Project) (*axernel.Agent, error) {
	agent, err := project.Agents.Find(ctx, agentName)
	if !errors.Is(err, axernel.ErrNotFound) {
		return agent, err
	}
	return project.Agents.Create(ctx, axernel.AgentParams{
		Name:           agentName,
		Model:          "deepseek-v4.1-flash",
		Environment:    "default",
		Instructions:   "Answer the question briefly.",
		InputSchema:    axernel.SchemaOf[Question](),
		OutputSchema:   axernel.SchemaOf[Answer](),
		MaxSteps:       10,
		TimeoutMinutes: 5,
	})
}

// watch prints what the agent does until it stops, then returns the finished run.
func watch(ctx context.Context, run *axernel.Run) (*axernel.Run, error) {
	for event, err := range run.Events(ctx) {
		if err != nil {
			return nil, err
		}
		switch event.Type {
		case axernel.EventToolStarted:
			fmt.Println("  using", event.ToolName)
		case axernel.EventMessage:
			fmt.Println("  says", event.Text)
		}
	}
	return run.Wait(ctx)
}

func askUser(questions []axernel.RunQuestion) (map[string]string, error) {
	input := bufio.NewReader(os.Stdin)
	answers := map[string]string{}
	for _, question := range questions {
		fmt.Println(question.Prompt)
		fmt.Print("> ")
		answer, err := input.ReadString('\n')
		if err != nil {
			return nil, err
		}
		answers[question.ID] = strings.TrimSpace(answer)
	}
	return answers, nil
}
