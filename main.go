package main

import (
	agents "AgentADK/agents"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

func main() {
	godotenv.Load()
	apikey := os.Getenv("GOOGLE_API_KEY")
	if apikey == "" {
		fmt.Println("GOOGLE_API_KEY environment variable is not set.")
		return
	}

	ctx := context.Background()
	model, err := gemini.NewModel(ctx, "gemini-2.5-flash-lite", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})

	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}
	orchestratorAgent, err := agents.CreateOrchestratorAgent(ctx, model)
	if err != nil {
		log.Fatalf("Failed to create orchestrator agent: %v", err)
	}

	sessionService := session.InMemoryService()
	sess, err := sessionService.Create(ctx, &session.CreateRequest{
		AppName: "tutor_app",
		UserID:  "user_1",
	})
	if err != nil {
		log.Fatal(err)
	}
	r, err := runner.New(runner.Config{
		AppName:        "tutor_app",
		Agent:          orchestratorAgent,
		SessionService: sessionService,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Ask the tutor anything (type 'exit' to quit):")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()
		if strings.ToLower(input) == "exit" {
			break
		}
		userMsg := &genai.Content{
			Parts: []*genai.Part{{Text: input}},
			Role:  string(genai.RoleUser),
		}
		for event, err := range r.Run(ctx, "user_1", sess.Session.ID(), userMsg, agent.RunConfig{}) {
			if err != nil {
				log.Fatal(err)
			}
			if event.Content != nil {
				for _, part := range event.Content.Parts {
					if part.Text != "" {
						fmt.Printf("[%s]: %s\n", event.Author, part.Text)
					}
				}
			}
		}
		fmt.Println()
	}

}
