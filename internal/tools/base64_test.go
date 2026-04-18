package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestBase64Handler(t *testing.T) {
	tests := []struct {
		name      string
		input     Base64Input
		wantIsErr bool
		check     func(t *testing.T, out Base64Output)
	}{
		// encode
		{
			name: "encode: hello world",
			input: Base64Input{
				Input:  "Hello, World!",
				Action: "encode",
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "SGVsbG8sIFdvcmxkIQ==" {
					t.Errorf("result = %q, want %q", out.Result, "SGVsbG8sIFdvcmxkIQ==")
				}
				if out.ByteLength != 13 {
					t.Errorf("byteLength = %d, want 13", out.ByteLength)
				}
			},
		},
		{
			name: "encode: empty string",
			input: Base64Input{
				Input:  "",
				Action: "encode",
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "" {
					t.Errorf("result = %q, want empty", out.Result)
				}
				if out.ByteLength != 0 {
					t.Errorf("byteLength = %d, want 0", out.ByteLength)
				}
			},
		},
		{
			name: "encode: URL-safe",
			input: Base64Input{
				Input:   "subjects?_d",
				Action:  "encode",
				URLSafe: true,
			},
			check: func(t *testing.T, out Base64Output) {
				// Standard: c3ViamVjdHM/X2Q=
				// URL-safe: c3ViamVjdHM_X2Q=
				if out.Result != "c3ViamVjdHM_X2Q=" {
					t.Errorf("result = %q, want %q", out.Result, "c3ViamVjdHM_X2Q=")
				}
			},
		},
		{
			name: "encode: unicode",
			input: Base64Input{
				Input:  "こんにちは",
				Action: "encode",
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "44GT44KT44Gr44Gh44Gv" {
					t.Errorf("result = %q, want %q", out.Result, "44GT44KT44Gr44Gh44Gv")
				}
				if out.ByteLength != 15 {
					t.Errorf("byteLength = %d, want 15", out.ByteLength)
				}
			},
		},
		// decode
		{
			name: "decode: hello world",
			input: Base64Input{
				Input:  "SGVsbG8sIFdvcmxkIQ==",
				Action: "decode",
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "Hello, World!" {
					t.Errorf("result = %q, want %q", out.Result, "Hello, World!")
				}
				if out.ByteLength != 13 {
					t.Errorf("byteLength = %d, want 13", out.ByteLength)
				}
			},
		},
		{
			name: "decode: URL-safe",
			input: Base64Input{
				Input:   "c3ViamVjdHM_X2Q=",
				Action:  "decode",
				URLSafe: true,
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "subjects?_d" {
					t.Errorf("result = %q, want %q", out.Result, "subjects?_d")
				}
			},
		},
		{
			name: "decode: invalid base64",
			input: Base64Input{
				Input:  "not-valid-base64!@#",
				Action: "decode",
			},
			wantIsErr: true,
		},
		// default action
		{
			name: "default action is encode",
			input: Base64Input{
				Input: "test",
			},
			check: func(t *testing.T, out Base64Output) {
				if out.Result != "dGVzdA==" {
					t.Errorf("result = %q, want %q", out.Result, "dGVzdA==")
				}
			},
		},
		// unknown action
		{
			name: "unknown action",
			input: Base64Input{
				Input:  "test",
				Action: "unknown",
			},
			wantIsErr: true,
		},
		// size limit
		{
			name: "input exceeds size limit",
			input: Base64Input{
				Input:  strings.Repeat("a", maxBase64InputBytes+1),
				Action: "encode",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[Base64Input]{
				Arguments: tt.input,
			}
			result, err := base64Handler(context.Background(), nil, params)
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

			var out Base64Output
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("failed to parse output JSON: %v", err)
			}

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
