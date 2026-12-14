package learner

import (
	"slices"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
)

var memorySchema = &ai.JSONSchema{Name: "learner_memory", Schema: object(map[string]any{
	"summary": field("string"),
	"items": array(object(map[string]any{
		"kind": field("string"), "text": field("string"), "projectId": nullable("string"),
		"conceptId": nullable("string"), "evidence": field("string"),
	})),
})}

var reviewSchema = &ai.JSONSchema{Name: "weekly_plan_review", Schema: object(map[string]any{
	"summary": field("string"), "insights": array(field("string")),
	"changes": array(object(map[string]any{
		"kind": field("string"), "title": field("string"), "reason": field("string"),
		"stepId": nullable("string"), "taskId": nullable("string"), "afterStepId": nullable("string"),
		"newTitle": nullable("string"), "newSummary": nullable("string"),
		"tasks": map[string]any{"type": []string{"array", "null"}, "items": object(map[string]any{
			"kind": field("string"), "title": field("string"), "minutes": field("integer"),
		})},
	})),
})}

var examplesSchema = &ai.JSONSchema{Name: "task_examples", Schema: object(map[string]any{
	"items": array(object(map[string]any{
		"kind": field("string"), "index": nullable("integer"), "title": field("string"),
		"summary": field("string"), "sourceName": nullable("string"), "body": nullable("string"),
		"conceptId": nullable("string"),
	})),
})}

func object(properties map[string]any) map[string]any {
	required := make([]string, 0, len(properties))
	for key := range properties {
		required = append(required, key)
	}
	slices.Sort(required)
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

func field(kind string) map[string]any    { return map[string]any{"type": kind} }
func nullable(kind string) map[string]any { return map[string]any{"type": []string{kind, "null"}} }
func array(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}
