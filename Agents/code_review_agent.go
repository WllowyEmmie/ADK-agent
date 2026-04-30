package agents

import (
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/remoteagent"
)

    func CreateCodeReviewerAgent() (agent.Agent, error) {
        return remoteagent.NewA2A(remoteagent.A2AConfig{
            Name:            "code_reviewer",
            Description:     "Handles programming questions, code review, debugging, and identifying bugs in pasted code.",
            AgentCardSource: "http://localhost:8001",
        })
    }
