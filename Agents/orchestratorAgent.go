package agents

import (
	"context"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
)

func CreateOrchestratorAgent(ctx context.Context, llm model.LLM) (agent.Agent, error) {
	science, err := CreateScienceTeachAgent(ctx, llm)
	if err != nil {
		return nil, err
	}

	math, err := CreateMathTeacherAgent(ctx, llm)
	if err != nil {
		return nil, err
	}

	history, err := CreateHistoryTeacherAgent(ctx, llm)
	if err != nil {
		return nil, err
	}
	codeReviewer, err := CreateCodeReviewerAgent()
	if err != nil {
		return nil, err
	}

	orchestratorAgent, err := llmagent.New(llmagent.Config{
		Name:        "orchestrator_agent",
		Model:       llm,
		Description: "Orchestrator Agent",
		// orchestrator instruction
		Instruction: `You are a routing coordinator. You NEVER answer questions yourself.
						You MUST immediately transfer every question to exactly one specialist agent:
						- math_agent: for any mathematics, equations, algebra, calculus
						- science_agent: for biology, chemistry, physics, earth science  
						- history_agent: for history, events, people, countries, culture
						- code_reviewer: for programming questions, syntax errors code review, debugging, and identifying bugs in pasted code.

						Transfer immediately without any preamble.`,
		SubAgents: []agent.Agent{science, math, history, codeReviewer},
	})
	if err != nil {
		return nil, err
	}
	return orchestratorAgent, nil
}
