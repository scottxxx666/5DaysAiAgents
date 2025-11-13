package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/artifact"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/session"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/agenttool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	ctx := context.Background()

	// modelName := "gemini-2.5-flash"
	modelName := "gemini-2.5-flash-lite"
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	researchAgent, err := llmagent.New(llmagent.Config{
		Name:  "research_agent",
		Model: model,
		Description: `ou are a specialized research agent. Your only job is to use the
    google_search tool to find 2-3 pieces of relevant information on the given topic and present the findings with citations.`,
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
		OutputKey: "research_findings",
	})
	if err != nil {
		log.Fatalf("Failed to create research agent: %v", err)
	}

	summaryAgernt, err := llmagent.New(llmagent.Config{
		Name:  "summary_agent",
		Model: model,
		Description: `Read the provided research findings: {research_findings}
Create a concise summary as a bulleted list with 3-5 key points.`,
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
		OutputKey: "final_summary",
	})
	if err != nil {
		log.Fatalf("Failed to create summary agent: %v", err)
	}

	rootAgent, err := llmagent.New(llmagent.Config{
		Name:  "reaserch_orchestrator",
		Model: model,
		Description: `You are a research coordinator. Your goal is to answer the user's query by orchestrating a workflow.
1. First, you MUST call the "research_agent" tool to find relevant information on the topic provided by the user.
2. Next, after receiving the research findings, you MUST call the "summary_agent" tool to create a concise summary.
3. Finally, present the final summary clearly to the user as your response.`,
		Tools: []tool.Tool{
			agenttool.New(researchAgent, nil),
			agenttool.New(summaryAgernt, nil),
		},
	})

	config := &adk.Config{
		AgentLoader:     services.NewSingleAgentLoader(rootAgent),
		SessionService:  session.InMemoryService(),
		ArtifactService: artifact.InMemoryService(),
	}

	l := full.NewLauncher()
	err = l.Execute(ctx, config, os.Args[1:])
	if err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
