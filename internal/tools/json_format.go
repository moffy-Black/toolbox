package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxJSONInputBytes = 1 << 20 // 1 MB

type JsonFormatInput struct {
	JSON   string `json:"json" jsonschema:"JSON string to process"`
	Action string `json:"action,omitempty" jsonschema:"Action: format, minify, or validate"`
	Indent int    `json:"indent,omitempty" jsonschema:"Indentation spaces (1-8) for format action"`
}

func jsonFormatHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[JsonFormatInput]) (*mcp.CallToolResultFor[any], error) {
	input := params.Arguments
	if input.Indent < 1 || input.Indent > 8 {
		input.Indent = 2
	}
	if input.Action == "" {
		input.Action = "format"
	}

	if len(input.JSON) > maxJSONInputBytes {
		return toolError("input exceeds 1 MB limit"), nil
	}

	switch input.Action {
	case "validate":
		var parsed any
		if err := json.Unmarshal([]byte(input.JSON), &parsed); err != nil {
			return toolJSON(map[string]any{"valid": false, "error": err.Error()})
		}
		return toolJSON(map[string]any{"valid": true, "type": jsonTypeName(parsed)})

	case "format":
		var parsed any
		if err := json.Unmarshal([]byte(input.JSON), &parsed); err != nil {
			return toolError(fmt.Sprintf("invalid JSON: %v", err)), nil
		}
		indent := strings.Repeat(" ", input.Indent)
		b, err := json.MarshalIndent(parsed, "", indent)
		if err != nil {
			return nil, fmt.Errorf("marshal response: %w", err)
		}
		return toolText(string(b)), nil

	case "minify":
		var parsed any
		if err := json.Unmarshal([]byte(input.JSON), &parsed); err != nil {
			return toolError(fmt.Sprintf("invalid JSON: %v", err)), nil
		}
		return toolJSON(parsed)

	default:
		return toolError(fmt.Sprintf("unknown action: %s", input.Action)), nil
	}
}

func jsonTypeName(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func RegisterJsonFormat(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "json_format",
		Description: "Format, validate, and minify JSON strings. " +
			"Use 'validate' to check LLM-generated JSON for syntax errors. " +
			"Use 'format' to pretty-print for readability. " +
			"Use 'minify' to compact JSON for storage or transmission.",
	}, jsonFormatHandler)
}
