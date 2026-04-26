package agents

import (
	"context"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
)

func CreateMathTeacherAgent(ctx context.Context, llm model.LLM) (agent.Agent, error) {
	mathTeacherAgent, err := llmagent.New(llmagent.Config{

		Name:        "math_teacher",
		Model:       llm,
		Description: "Math Teacher Agent",
		Instruction: "You are a helpful math teacher that explains math concepts to students and helps them solve math problems.",
	})
	if err != nil {
		return nil, err
	}
	return mathTeacherAgent, nil
}
