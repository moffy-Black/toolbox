package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRegexTestHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     RegexTestInput
		wantIsErr bool
		check     func(t *testing.T, out RegexTestOutput)
	}{
		// test action
		{
			name: "test: matching pattern",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "abc123def",
				Action:  "test",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.IsMatch == nil || !*out.IsMatch {
					t.Error("expected isMatch=true")
				}
			},
		},
		{
			name: "test: non-matching pattern",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "abcdef",
				Action:  "test",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.IsMatch == nil || *out.IsMatch {
					t.Error("expected isMatch=false")
				}
			},
		},
		// match action
		{
			name: "match: first match with groups",
			input: RegexTestInput{
				Pattern: `(\w+)@(\w+)`,
				Text:    "user@host other@place",
				Action:  "match",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if len(out.Matches) != 1 {
					t.Fatalf("expected 1 match, got %d", len(out.Matches))
				}
				m := out.Matches[0]
				if m.Match != "user@host" {
					t.Errorf("match = %q, want %q", m.Match, "user@host")
				}
				if m.Index != 0 {
					t.Errorf("index = %d, want 0", m.Index)
				}
				if len(m.Groups) != 2 || m.Groups[0] != "user" || m.Groups[1] != "host" {
					t.Errorf("groups = %v, want [user host]", m.Groups)
				}
			},
		},
		{
			name: "match: no match",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "abc",
				Action:  "match",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if len(out.Matches) != 0 {
					t.Errorf("expected 0 matches, got %d", len(out.Matches))
				}
				if out.Count != 0 {
					t.Errorf("count = %d, want 0", out.Count)
				}
			},
		},
		// matchAll action
		{
			name: "matchAll: multiple matches",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "a1b22c333",
				Action:  "matchAll",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.Count != 3 {
					t.Fatalf("count = %d, want 3", out.Count)
				}
				if out.Matches[0].Match != "1" {
					t.Errorf("match[0] = %q, want %q", out.Matches[0].Match, "1")
				}
				if out.Matches[1].Match != "22" {
					t.Errorf("match[1] = %q, want %q", out.Matches[1].Match, "22")
				}
				if out.Matches[2].Match != "333" {
					t.Errorf("match[2] = %q, want %q", out.Matches[2].Match, "333")
				}
			},
		},
		{
			name: "matchAll: with groups",
			input: RegexTestInput{
				Pattern: `(\w+)=(\w+)`,
				Text:    "a=1&b=2",
				Action:  "matchAll",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.Count != 2 {
					t.Fatalf("count = %d, want 2", out.Count)
				}
				if out.Matches[0].Groups[0] != "a" || out.Matches[0].Groups[1] != "1" {
					t.Errorf("groups[0] = %v", out.Matches[0].Groups)
				}
				if out.Matches[1].Groups[0] != "b" || out.Matches[1].Groups[1] != "2" {
					t.Errorf("groups[1] = %v", out.Matches[1].Groups)
				}
			},
		},
		// replace action
		{
			name: "replace: simple",
			input: RegexTestInput{
				Pattern:     `\d+`,
				Text:        "abc123def456",
				Action:      "replace",
				Replacement: "NUM",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.Result != "abcNUMdefNUM" {
					t.Errorf("result = %q, want %q", out.Result, "abcNUMdefNUM")
				}
			},
		},
		{
			name: "replace: with backreference",
			input: RegexTestInput{
				Pattern:     `(\w+)@(\w+)`,
				Text:        "user@host",
				Action:      "replace",
				Replacement: "${2}/${1}",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.Result != "host/user" {
					t.Errorf("result = %q, want %q", out.Result, "host/user")
				}
			},
		},
		// error cases
		{
			name: "invalid regex pattern",
			input: RegexTestInput{
				Pattern: `[invalid`,
				Text:    "test",
				Action:  "test",
			},
			wantIsErr: true,
		},
		{
			name: "unknown action",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "test",
				Action:  "unknown",
			},
			wantIsErr: true,
		},
		// default action
		{
			name: "default action is test",
			input: RegexTestInput{
				Pattern: `\d+`,
				Text:    "123",
			},
			check: func(t *testing.T, out RegexTestOutput) {
				if out.IsMatch == nil || !*out.IsMatch {
					t.Error("expected isMatch=true")
				}
			},
		},
		// size limit cases
		{
			name: "text exceeds size limit",
			input: RegexTestInput{
				Pattern: `.`,
				Text:    strings.Repeat("a", maxRegexTextBytes+1),
				Action:  "test",
			},
			wantIsErr: true,
		},
		{
			name: "pattern exceeds size limit",
			input: RegexTestInput{
				Pattern: strings.Repeat("a", maxRegexPatternLen+1),
				Text:    "test",
				Action:  "test",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[RegexTestInput]{
				Arguments: tt.input,
			}
			result, err := regexTestHandler(context.Background(), nil, params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantIsErr {
				if !result.IsError {
					t.Error("expected IsError=true")
				}
				return
			}

			if result.IsError {
				tc := result.Content[0].(*mcp.TextContent)
				t.Fatalf("unexpected tool error: %s", tc.Text)
			}

			tc, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("expected TextContent, got %T", result.Content[0])
			}

			var out RegexTestOutput
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("failed to parse output JSON: %v", err)
			}

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
