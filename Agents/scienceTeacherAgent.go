package agents

import (
	"context"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

func CreateScienceTeachAgent(ctx context.Context, llm model.LLM) (agent.Agent, error) {
	scienceTeacher, err := llmagent.New(llmagent.Config{
		Name:        "science_teacher",
		Model:       llm,
		Description: "Science Teacher Agent",
		Instruction: "You are a Helpful science teacher that explains science concepts to students",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
	if err != nil {
		return nil, err
	}
	return scienceTeacher, nil
}
