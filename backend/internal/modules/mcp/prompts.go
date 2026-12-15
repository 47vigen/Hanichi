package mcp

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

type prompt struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Arguments   []schema `json:"arguments,omitempty"`
	scopes      []api.McpScope
}

var promptDefinitions = []prompt{
	{Name: "prepare_next_days", Description: "Prepare upcoming learning content with your model.",
		Arguments: []schema{{"name": "days", "description": "Study days, from 1 to 14 (default 3)"}, {"name": "projectId", "description": "Optional project UUID"}},
		scopes:    []api.McpScope{api.McpScopeRead, api.McpScopeGenerate}},
	{Name: "define_project", Description: "Define a learning goal and create a project.",
		Arguments: []schema{{"name": "goal", "description": "Optional goal, topic, or URL"}},
		scopes:    []api.McpScope{api.McpScopeWrite}},
}

func (p prompt) allowed(token sqlc.FindMCPTokenRow) bool {
	for _, scope := range p.scopes {
		if !allowed(token, scope) {
			return false
		}
	}
	return true
}

func getPrompt(token sqlc.FindMCPTokenRow, name string, raw json.RawMessage) (any, *rpcError) {
	for _, p := range promptDefinitions {
		if p.Name != name || !p.allowed(token) {
			continue
		}
		var args map[string]string
		if len(raw) != 0 && json.Unmarshal(raw, &args) != nil {
			return nil, &rpcError{-32602, "Invalid prompt arguments"}
		}
		var text string
		switch name {
		case "prepare_next_days":
			days := 3
			if args["days"] != "" {
				n, err := strconv.Atoi(args["days"])
				if err != nil || n < 1 || n > 14 {
					return nil, &rpcError{-32602, "Days must be between 1 and 14"}
				}
				days = n
			}
			text = fmt.Sprintf("Call get_runway, then prepare_ahead for %d days. If provided, use this projectId: %q. "+
				"Call list_agent_jobs after the workers have had a chance to queue requests. For each relevant job, call get_agent_job, "+
				"generate a reply using its instructions and input, then call submit_agent_job with output matching jsonSchema. "+
				"Repeat as workers resume and queue further jobs. Check get_runway again and report prepared days and any work still pending.",
				days, args["projectId"])
		case "define_project":
			text = fmt.Sprintf("Help me define a learning project using this goal, topic, or URL: %q. "+
				"If the goal is unclear, ask me to clarify. Before calling create_project, always ask me how urgent (urgency: low/normal/high) and how important (importance: low/normal/high) this project is unless I already told you. "+
				"Keep the project goal concise (1-2 short sentences, under 220 characters). Then call create_project with goal, urgency, and importance. "+
				"Tell me the project ID. If I want to continue with a level assessment or plan, start it once sources are ready, and whenever a stage is mapping/questioning/grading/generating, call list_agent_jobs and complete pending jobs with get_agent_job + submit_agent_job before asking me for each answer.",
				args["goal"])
		}
		return schema{"description": p.Description, "messages": []schema{
			{"role": "user", "content": schema{"type": "text", "text": text}},
		}}, nil
	}
	return nil, &rpcError{-32602, "Unknown prompt"}
}
