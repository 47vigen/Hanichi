package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/assessment"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/learner"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/practice"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/progress"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/projects"
)

type Services struct {
	Projects   *projects.Service
	Plan       *plan.Service
	Practice   *practice.Service
	Learner    *learner.Service
	Progress   *progress.Service
	Assessment *assessment.Service
}

type tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema schema `json:"inputSchema"`
	scope       api.McpScope
	run         func(context.Context, uuid.UUID, json.RawMessage) (any, error)
}

type schema map[string]any

func object(properties schema, required ...string) schema {
	if properties == nil {
		properties = schema{}
	}
	out := schema{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) != 0 {
		out["required"] = required
	}
	return out
}

var (
	idField          = schema{"type": "string", "format": "uuid"}
	textField        = schema{"type": "string"}
	tzField          = schema{"type": "string", "description": "IANA time zone, defaults to Asia/Tehran"}
	errToolArguments = errors.New("آرگومان‌های ابزار معتبر نیستند.")
)

func bind[T, R any](name, description string, scope api.McpScope, input schema, call func(context.Context, uuid.UUID, T) (R, error)) tool {
	return tool{Name: name, Description: description, InputSchema: input, scope: scope,
		run: func(ctx context.Context, userID uuid.UUID, raw json.RawMessage) (any, error) {
			var args T
			if len(raw) == 0 {
				raw = json.RawMessage("{}")
			}
			if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' {
				return nil, errToolArguments
			}
			d := json.NewDecoder(bytes.NewReader(raw))
			d.DisallowUnknownFields()
			if err := d.Decode(&args); err != nil {
				return nil, errToolArguments
			}
			return call(ctx, userID, args)
		}}
}

type noArgs struct{}
type projectArgs struct {
	ProjectID uuid.UUID `json:"projectId"`
}

type feasibilityArgs struct {
	ProjectID        uuid.UUID     `json:"projectId"`
	DailyMinutes     *int          `json:"dailyMinutes,omitempty"`
	StudyDaysPerWeek *int          `json:"studyDaysPerWeek,omitempty"`
	TargetDate       *openapi.Date `json:"targetDate,omitempty"`
	ClearTargetDate  bool          `json:"clearTargetDate,omitempty"`
	TZ               *string       `json:"tz,omitempty"`
}

type startPlanArgs struct {
	ProjectID uuid.UUID `json:"projectId"`
	api.PlanCreateInput
}
type taskArgs struct {
	TaskID uuid.UUID `json:"taskId"`
}
type zoneArgs struct {
	TZ *string `json:"tz"`
}
type agentJobArgs struct {
	JobID uuid.UUID `json:"jobId"`
}
type submitJobArgs struct {
	agentJobArgs
	Output json.RawMessage `json:"output"`
}
type markDoneArgs struct {
	taskArgs
	Done *bool `json:"done"`
}
type quizArgs struct {
	ItemID uuid.UUID `json:"itemId"`
	api.QuizAnswerInput
}
type addCardsArgs struct {
	projectArgs
	Cards []api.CardCreate `json:"cards"`
}
type prepareArgs struct {
	Days      int        `json:"days"`
	ProjectID *uuid.UUID `json:"projectId"`
}
type addSourceArgs struct {
	projectArgs
	api.SourceCreate
}
type submitAssessmentArgs struct {
	projectArgs
	SelfCheck *api.SelfCheckInput `json:"selfCheck"`
	Answers   *api.AnswersInput   `json:"answers"`
}

func toolsFor(s *Service, svc Services) []tool {
	read, write, generate := api.McpScopeRead, api.McpScopeWrite, api.McpScopeGenerate
	none := object(nil)
	project := object(schema{"projectId": idField}, "projectId")
	task := object(schema{"taskId": idField}, "taskId")
	zone := object(schema{"tz": tzField})
	return []tool{
		bind("list_projects", "List the learner’s projects.", read, none,
			func(ctx context.Context, u uuid.UUID, _ noArgs) ([]api.ProjectSummary, error) {
				return svc.Projects.List(ctx, u)
			}),
		bind("get_project", "Read a project and its sources.", read, project,
			func(ctx context.Context, u uuid.UUID, in projectArgs) (api.Project, error) {
				return svc.Projects.Get(ctx, u, in.ProjectID)
			}),
		bind("get_plan", "Read a project’s learning plan and task summaries.", read, project,
			func(ctx context.Context, u uuid.UUID, in projectArgs) (api.Plan, error) {
				return svc.Plan.Get(ctx, u, in.ProjectID)
			}),
		bind("get_today", "Read today’s learning tasks.", read, zone,
			func(ctx context.Context, u uuid.UUID, in zoneArgs) (api.Today, error) {
				return svc.Plan.Today(ctx, u, zoneOrDefault(in.TZ))
			}),
		bind("get_task", "Read a task, including generated lesson Markdown.", read, task,
			func(ctx context.Context, u uuid.UUID, in taskArgs) (api.TaskDetail, error) {
				return svc.Plan.GetTask(ctx, u, in.TaskID)
			}),
		bind("get_progress", "Read learning progress and activity for a date range.", read,
			object(schema{"projectId": idField, "tz": tzField, "from": schema{"type": "string", "format": "date"}, "to": schema{"type": "string", "format": "date"}}),
			svc.Progress.Get),
		bind("get_learner_memory", "Read learning preferences and memory items.", read, none,
			func(ctx context.Context, u uuid.UUID, _ noArgs) (api.LearnerMemory, error) {
				return svc.Learner.Memory(ctx, u)
			}),
		bind("get_learner_card", "Read the learner card (goal, level, style, schedule, focus) and the top current memory items as compact text.", read, none,
			func(ctx context.Context, u uuid.UUID, _ noArgs) (learnerCardText, error) {
				text, err := svc.Learner.CardText(ctx, u)
				return learnerCardText{Text: text}, err
			}),
		bind("ask_my_memory", "Ask a question about the learner’s own learning (what they know, struggle with, how they study). In agent mode the learner’s data is returned for you to answer; otherwise the server answers and this waits up to a minute.", generate,
			object(schema{"question": schema{"type": "string", "minLength": 3, "maxLength": 300}}, "question"),
			func(ctx context.Context, u uuid.UUID, in askMemoryArgs) (askMemoryResult, error) {
				return askMyMemory(ctx, svc.Learner, u, in.Question)
			}),
		bind("list_agent_jobs", "List pending and claimed AI generation jobs waiting for YOU (the connected MCP agent) to complete (concept mapping, assessment questions/grading, plans, lessons, quizzes, flashcards, exercises). Call this whenever an assessment/plan is loading or after start_assessment, submit_assessment, start_plan, or prepare_ahead.", read, none,
			func(ctx context.Context, u uuid.UUID, _ noArgs) ([]api.AgentJob, error) {
				return s.ListJobs(ctx, u)
			}),
		bind("get_runway", "Check how many study days are prepared and how many jobs need an agent.", read, zone,
			func(ctx context.Context, u uuid.UUID, in zoneArgs) (api.McpStatus, error) {
				return s.Status(ctx, u, zoneOrDefault(in.TZ))
			}),
		bind("create_project", "Create a learning project from a concise goal (1-2 short sentences, ideally <=220 chars — put any multi-phase syllabus verbatim in roadmapText, NOT goal) or URL. BEFORE calling this tool, ask the learner for both urgency (time pressure: low/normal/high) and importance (low/normal/high) unless they already stated them.", write,
			object(schema{
				"goal":             schema{"type": "string", "minLength": 1, "maxLength": 2000, "description": "Short, concise 1-2 sentence learning goal (ideally <=220 chars) or a single URL."},
				"roadmapText":      schema{"type": "string", "maxLength": 100000, "description": "Optional full syllabus or multi-phase roadmap pasted verbatim; saved as the project's authoritative roadmap source."},
				"roadmapTitle":     schema{"type": "string", "maxLength": 200, "description": "Optional display title for roadmapText."},
				"urgency":          priorityField("Time pressure / deadline urgency for daily scheduling: low (no rush), normal, high (urgent). Ask the learner before creating if not stated."),
				"importance":       priorityField("How important this project is to the learner: low (curiosity), normal, high (very important). Ask the learner before creating if not stated."),
				"dailyMinutes":     schema{"type": "integer", "minimum": 15, "maximum": 360, "description": "Optional project-specific daily study budget in minutes."},
				"studyDaysPerWeek": schema{"type": "integer", "minimum": 1, "maximum": 7, "description": "Optional project-specific study days per week (1-7)."},
				"targetDate":       schema{"type": "string", "format": "date", "description": "Optional project target date (YYYY-MM-DD)."},
			}, "goal"),
			func(ctx context.Context, u uuid.UUID, in api.ProjectCreate) (api.Project, error) {
				if utf8.RuneCountInString(in.Goal) > 2000 {
					return api.Project{}, errToolArguments
				}
				return svc.Projects.Create(ctx, u, in)
			}),
		bind("add_source", "Attach a web URL or plain text note/roadmap as a learning source to an existing project.", write,
			object(schema{
				"projectId": idField,
				"kind":      schema{"type": "string", "enum": []string{"url", "text"}, "description": "Source type: 'url' for a webpage/docs link, or 'text' for pasted study notes or a syllabus."},
				"role":      schema{"type": "string", "enum": []string{"reference", "roadmap"}, "description": "Use 'roadmap' when the text is the learner's authoritative curriculum/syllabus; defaults to 'reference'."},
				"url":       schema{"type": "string", "description": "Required when kind='url' (http/https URL)."},
				"text":      schema{"type": "string", "description": "Required when kind='text'."},
				"title":     schema{"type": "string", "description": "Optional display title for the source."},
				"crawl":     schema{"type": "boolean", "description": "For kind='url', whether to crawl linked docs pages under the same path."},
			}, "projectId", "kind"),
			func(ctx context.Context, u uuid.UUID, in addSourceArgs) (api.Source, error) {
				return svc.Projects.AddSource(ctx, u, in.ProjectID, in.SourceCreate)
			}),
		bind("save_reflection", "Save the learner’s reflection.", write,
			object(schema{"text": textField, "projectId": idField, "tz": tzField}, "text"), svc.Learner.SaveReflection),
		bind("mark_task_done", "Mark a learning task done, or undo it with done=false.", write,
			object(schema{"taskId": idField, "done": schema{"type": "boolean", "default": true}}, "taskId"),
			func(ctx context.Context, u uuid.UUID, in markDoneArgs) (api.PlanTask, error) {
				return svc.Plan.SetDone(ctx, u, in.TaskID, in.Done == nil || *in.Done)
			}),
		bind("add_memory_item", "Save a learner-provided fact or preference.", write,
			object(schema{"text": textField, "kind": schema{"type": "string", "enum": []string{"goal", "habit", "note", "preference", "strength", "weakness"}}, "projectId": idField}, "kind", "text"),
			svc.Learner.AddMemoryItem),
		bind("answer_quiz_item", "Submit a learner’s choice, cloze, or short answer.", write,
			object(schema{"itemId": idField, "choiceIndex": schema{"type": "integer"}, "text": textField, "texts": schema{"type": "array", "items": textField}}, "itemId"),
			func(ctx context.Context, u uuid.UUID, in quizArgs) (api.QuizItem, error) {
				return svc.Practice.AnswerQuiz(ctx, u, in.ItemID, in.QuizAnswerInput)
			}),
		bind("add_cards", "Add a batch of flashcards to a project.", write,
			object(schema{"projectId": idField, "cards": schema{"type": "array", "minItems": 1, "maxItems": 20,
				"items": object(schema{"kind": schema{"type": "string", "enum": []string{"basic", "cloze"}}, "front": textField, "back": textField, "annotationId": idField}, "kind", "front")}}, "projectId", "cards"),
			func(ctx context.Context, u uuid.UUID, in addCardsArgs) ([]api.Card, error) {
				if len(in.Cards) < 1 || len(in.Cards) > 20 {
					return nil, errToolArguments
				}
				return svc.Practice.CreateCards(ctx, u, in.ProjectID, in.Cards)
			}),
		bind("get_agent_job", "Claim a job and read its instructions, input, and exact output schema.", generate,
			object(schema{"jobId": idField}, "jobId"),
			func(ctx context.Context, u uuid.UUID, in agentJobArgs) (AgentInstructions, error) {
				return s.ClaimJob(ctx, u, in.JobID)
			}),
		bind("submit_agent_job", "Submit an output matching the job’s JSON schema. For text jobs (such as lessons or translations), pass the raw Markdown/plain text string directly as `output` — do NOT double-encode or wrap it in extra quotes. Returns `pageUrl` so you can share the direct Hanichi page link with the learner.", generate,
			object(schema{"jobId": idField, "output": schema{"description": "A JSON value matching the schema returned by get_agent_job."}}, "jobId", "output"),
			func(ctx context.Context, u uuid.UUID, in submitJobArgs) (map[string]any, error) {
				pageURL, err := s.SubmitJob(ctx, u, in.JobID, in.Output)
				out := map[string]any{"accepted": err == nil}
				if pageURL != "" {
					out["pageUrl"] = pageURL
				}
				return out, err
			}),
		bind("prepare_ahead", "Queue lesson and practice generation for 1 to 14 study days.", generate,
			object(schema{"days": schema{"type": "integer", "minimum": 1, "maximum": 14}, "projectId": idField}, "days"),
			func(ctx context.Context, u uuid.UUID, in prepareArgs) (prepareResult, error) {
				return s.prepareAhead(ctx, svc.Practice, u, in.Days, in.ProjectID)
			}),
		bind("get_assessment", "Read a project’s current level assessment. If status is 'mapping', 'questioning', or 'grading', DO NOT just poll this tool — call list_agent_jobs immediately and claim/complete any pending agent job so the assessment advances.", read, project,
			func(ctx context.Context, u uuid.UUID, in projectArgs) (api.Assessment, error) {
				return svc.Assessment.Get(ctx, u, in.ProjectID)
			}),
		bind("start_assessment", "Start a level assessment after the project’s sources are ready. In MCP/agent mode (when no server AI model is active), this queues a concept-mapping agent job and stays in status='mapping' until YOU complete it: immediately call list_agent_jobs, then get_agent_job + submit_agent_job, then call get_assessment to present the self-check concepts to the learner.", write, project,
			func(ctx context.Context, u uuid.UUID, in projectArgs) (api.Assessment, error) {
				return svc.Assessment.Start(ctx, u, in.ProjectID)
			}),
		bind("skip_assessment", "Start from zero without taking a level test (0 AI calls). Use this when the learner says they are an absolute beginner.", write, project,
			func(ctx context.Context, u uuid.UUID, in projectArgs) (api.Assessment, error) {
				return svc.Assessment.Skip(ctx, u, in.ProjectID)
			}),
		bind("submit_assessment", "Submit learner-provided self-check ratings or assessment answers. When all self-check ratings are 'none' or skipQuiz=true, it completes immediately with 0 extra AI calls. Otherwise if status becomes 'questioning' or 'grading', call list_agent_jobs and complete the pending job.", write, assessmentInput(),
			func(ctx context.Context, u uuid.UUID, in submitAssessmentArgs) (api.Assessment, error) {
				if in.SelfCheck != nil && in.Answers == nil {
					a, _, err := svc.Assessment.SubmitSelfCheck(ctx, u, in.ProjectID, *in.SelfCheck)
					return a, err
				}
				if in.Answers != nil && in.SelfCheck == nil {
					return svc.Assessment.SubmitAnswers(ctx, u, in.ProjectID, *in.Answers)
				}
				return api.Assessment{}, errToolArguments
			}),
		bind("get_plan_feasibility", "Estimate realistic required study hours, budget fit, and recommended target date or scope mode before generating a plan (0 AI calls).", read,
			object(schema{
				"projectId":        idField,
				"dailyMinutes":     schema{"type": "integer", "minimum": 15, "maximum": 360},
				"studyDaysPerWeek": schema{"type": "integer", "minimum": 1, "maximum": 7},
				"targetDate":       schema{"type": "string", "format": "date"},
				"clearTargetDate":  schema{"type": "boolean"},
				"tz":               tzField,
			}, "projectId"),
			func(ctx context.Context, u uuid.UUID, in feasibilityArgs) (api.PlanFeasibility, error) {
				return svc.Plan.Feasibility(ctx, u, in.ProjectID, plan.FeasibilityParams{
					DailyMinutes: in.DailyMinutes, StudyDaysPerWeek: in.StudyDaysPerWeek,
					TargetDate: in.TargetDate, ClearTargetDate: in.ClearTargetDate, Timezone: zoneOrDefault(in.TZ),
				})
			}),
		bind("start_plan", "Start generating a learning plan after the assessment is complete. Call get_plan_feasibility first when a targetDate is set so the learner can confirm scopeMode (full, core_first, overview, deepen). If plan status is 'generating', call list_agent_jobs and complete any pending plan jobs (including plan_part_2..4 for large plans).", write,
			object(schema{
				"projectId":        idField,
				"dailyMinutes":     schema{"type": "integer", "minimum": 15, "maximum": 360},
				"studyDaysPerWeek": schema{"type": "integer", "minimum": 1, "maximum": 7},
				"targetDate":       schema{"type": "string", "format": "date"},
				"clearTargetDate":  schema{"type": "boolean"},
				"scopeMode":        schema{"type": "string", "enum": []string{"full", "core_first", "overview", "deepen"}},
			}, "projectId"),
			func(ctx context.Context, u uuid.UUID, in startPlanArgs) (api.Plan, error) {
				opts := in.PlanCreateInput
				return svc.Plan.Start(ctx, u, in.ProjectID, false, &opts)
			}),
	}
}

func priorityField(description string) schema {
	return schema{"type": "string", "enum": []string{"low", "normal", "high"}, "description": description}
}

func assessmentInput() schema {
	rating := object(schema{"conceptId": idField, "rating": schema{"type": "string", "enum": []string{"know", "some", "none"}}}, "conceptId", "rating")
	answer := object(schema{
		"questionId":  idField,
		"choiceIndex": schema{"type": "integer"},
		"text":        textField,
		"dontKnow":    schema{"type": "boolean"},
		"skipped":     schema{"type": "boolean"},
		"confidence":  schema{"type": "string", "enum": []string{"sure", "unsure", "guess"}},
	}, "questionId", "dontKnow")
	return object(schema{"projectId": idField,
		"selfCheck": object(schema{"skipQuiz": schema{"type": "boolean"}, "ratings": schema{"type": "array", "items": rating}}, "ratings"),
		"answers":   object(schema{"answers": schema{"type": "array", "items": answer}}, "answers"),
	}, "projectId")
}

type learnerCardText struct {
	Text string `json:"text"`
}

type askMemoryArgs struct {
	Question string `json:"question"`
}

type askMemoryResult struct {
	Mode         string              `json:"mode"`
	Instructions string              `json:"instructions,omitempty"`
	Data         json.RawMessage     `json:"learnerData,omitempty"`
	Question     *api.MemoryQuestion `json:"question,omitempty"`
}

// askMyMemory hands an agent-mode client the data to answer from itself; otherwise the server
// answers through the normal question queue and the call waits briefly for the result.
func askMyMemory(ctx context.Context, svc *learner.Service, userID uuid.UUID, question string) (askMemoryResult, error) {
	if utf8.RuneCountInString(question) < 3 || utf8.RuneCountInString(question) > 300 {
		return askMemoryResult{}, errToolArguments
	}
	mode, err := svc.MemoryMode(ctx, userID)
	if err != nil {
		return askMemoryResult{}, err
	}
	if mode == "agent" {
		data, err := svc.MemoryContext(ctx, userID)
		return askMemoryResult{Mode: "agent", Instructions: learner.AnswerSystemPrompt + "\nQuestion: " + question,
			Data: json.RawMessage(data)}, err
	}
	q, err := svc.AskAndWait(ctx, userID, question, 60*time.Second)
	if err != nil {
		return askMemoryResult{}, err
	}
	return askMemoryResult{Mode: "server", Question: &q}, nil
}
