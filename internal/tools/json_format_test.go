package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestJsonFormatHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     JsonFormatInput
		wantText  string
		wantIsErr bool
		checkJSON func(t *testing.T, text string)
	}{
		{
			name: "format simple object",
			input: JsonFormatInput{
				JSON:   `{"name":"test","value":42}`,
				Action: "format",
				Indent: 2,
			},
			wantText: "{\n  \"name\": \"test\",\n  \"value\": 42\n}",
		},
		{
			name: "format with 4 spaces",
			input: JsonFormatInput{
				JSON:   `{"a":1}`,
				Action: "format",
				Indent: 4,
			},
			wantText: "{\n    \"a\": 1\n}",
		},
		{
			name: "format defaults to 2 spaces",
			input: JsonFormatInput{
				JSON:   `{"a":1}`,
				Action: "format",
			},
			wantText: "{\n  \"a\": 1\n}",
		},
		{
			name: "default action is format",
			input: JsonFormatInput{
				JSON: `{"a":1}`,
			},
			wantText: "{\n  \"a\": 1\n}",
		},
		{
			name: "minify",
			input: JsonFormatInput{
				JSON:   "{\n  \"name\": \"test\",\n  \"value\": 42\n}",
				Action: "minify",
			},
			wantText: `{"name":"test","value":42}`,
		},
		{
			name: "validate valid JSON object",
			input: JsonFormatInput{
				JSON:   `{"valid": true}`,
				Action: "validate",
			},
			checkJSON: func(t *testing.T, text string) {
				var result map[string]any
				if err := json.Unmarshal([]byte(text), &result); err != nil {
					t.Fatalf("failed to parse result: %v", err)
				}
				if result["valid"] != true {
					t.Errorf("expected valid=true, got %v", result["valid"])
				}
				if result["type"] != "object" {
					t.Errorf("expected type=object, got %v", result["type"])
				}
			},
		},
		{
			name: "validate valid JSON array returns array type",
			input: JsonFormatInput{
				JSON:   `[1,2,3]`,
				Action: "validate",
			},
			checkJSON: func(t *testing.T, text string) {
				var result map[string]any
				if err := json.Unmarshal([]byte(text), &result); err != nil {
					t.Fatalf("failed to parse result: %v", err)
				}
				if result["type"] != "array" {
					t.Errorf("expected type=array, got %v", result["type"])
				}
			},
		},
		{
			name: "validate invalid JSON",
			input: JsonFormatInput{
				JSON:   `{invalid}`,
				Action: "validate",
			},
			checkJSON: func(t *testing.T, text string) {
				var result map[string]any
				if err := json.Unmarshal([]byte(text), &result); err != nil {
					t.Fatalf("failed to parse result: %v", err)
				}
				if result["valid"] != false {
					t.Errorf("expected valid=false, got %v", result["valid"])
				}
				if result["error"] == nil || result["error"] == "" {
					t.Error("expected error message for invalid JSON")
				}
			},
		},
		{
			name: "format invalid JSON returns error",
			input: JsonFormatInput{
				JSON:   `{not json}`,
				Action: "format",
			},
			wantIsErr: true,
		},
		{
			name: "minify invalid JSON returns error",
			input: JsonFormatInput{
				JSON:   `{not json}`,
				Action: "minify",
			},
			wantIsErr: true,
		},
		{
			name: "unknown action returns error",
			input: JsonFormatInput{
				JSON:   `{}`,
				Action: "unknown",
			},
			wantIsErr: true,
		},
		{
			name: "format array",
			input: JsonFormatInput{
				JSON:   `[1,2,3]`,
				Action: "format",
				Indent: 2,
			},
			wantText: "[\n  1,\n  2,\n  3\n]",
		},
		{
			name: "minify array",
			input: JsonFormatInput{
				JSON:   "[\n  1,\n  2,\n  3\n]",
				Action: "minify",
			},
			wantText: "[1,2,3]",
		},
		{
			name: "indent out of range defaults to 2",
			input: JsonFormatInput{
				JSON:   `{"a":1}`,
				Action: "format",
				Indent: 100,
			},
			wantText: "{\n  \"a\": 1\n}",
		},
		{
			name: "input exceeds size limit",
			input: JsonFormatInput{
				JSON:   strings.Repeat("x", maxJSONInputBytes+1),
				Action: "validate",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[JsonFormatInput]{
				Arguments: tt.input,
			}
			result, err := jsonFormatHandler(context.Background(), nil, params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("expected result, got nil")
			}

			if tt.wantIsErr {
				if !result.IsError {
					t.Error("expected IsError=true")
				}
				return
			}

			if len(result.Content) == 0 {
				t.Fatal("expected content, got empty")
			}

			tc, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("expected TextContent, got %T", result.Content[0])
			}

			if tt.checkJSON != nil {
				tt.checkJSON(t, tc.Text)
				return
			}

			if tc.Text != tt.wantText {
				t.Errorf("got:\n%s\nwant:\n%s", tc.Text, tt.wantText)
			}
		})
	}
}
