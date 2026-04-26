package agents

import (
	"context"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
)

func CreateHistoryTeacherAgent(ctx context.Context, llm model.LLM) (agent.Agent, error) {
	historyTeacherAgent, err := llmagent.New(llmagent.Config{
		Name:        "history_teacher",
		Model:       llm,
		Description: "History Teacher Agent",
		Instruction: "You are a helpful history teacher that explains historical events and contexts to students.",
	})
	if err != nil {
		return nil, err
	}
	return historyTeacherAgent, nil
}
