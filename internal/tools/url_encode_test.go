package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestUrlEncodeHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     UrlEncodeInput
		wantIsErr bool
		want      string
	}{
		{
			name: "encode query: ascii",
			input: UrlEncodeInput{
				Input:  "hello world",
				Action: "encode",
				Mode:   "query",
			},
			want: "hello+world",
		},
		{
			name: "encode query: symbols",
			input: UrlEncodeInput{
				Input:  "a&b=c?d#e",
				Action: "encode",
				Mode:   "query",
			},
			want: "a%26b%3Dc%3Fd%23e",
		},
		{
			name: "encode query: japanese",
			input: UrlEncodeInput{
				Input:  "こんにちは",
				Action: "encode",
				Mode:   "query",
			},
			want: "%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF",
		},
		{
			name: "encode query: empty",
			input: UrlEncodeInput{
				Input:  "",
				Action: "encode",
				Mode:   "query",
			},
			want: "",
		},
		{
			name: "decode query",
			input: UrlEncodeInput{
				Input:  "hello+world",
				Action: "decode",
				Mode:   "query",
			},
			want: "hello world",
		},
		{
			name: "decode query: japanese",
			input: UrlEncodeInput{
				Input:  "%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF",
				Action: "decode",
				Mode:   "query",
			},
			want: "こんにちは",
		},
		{
			name: "decode query: invalid",
			input: UrlEncodeInput{
				Input:  "%zz",
				Action: "decode",
				Mode:   "query",
			},
			wantIsErr: true,
		},
		{
			name: "encode path: space and slash",
			input: UrlEncodeInput{
				Input:  "foo/bar baz",
				Action: "encode",
				Mode:   "path",
			},
			want: "foo%2Fbar%20baz",
		},
		{
			name: "decode path",
			input: UrlEncodeInput{
				Input:  "foo%2Fbar%20baz",
				Action: "decode",
				Mode:   "path",
			},
			want: "foo/bar baz",
		},
		{
			name: "decode path: invalid",
			input: UrlEncodeInput{
				Input:  "%",
				Action: "decode",
				Mode:   "path",
			},
			wantIsErr: true,
		},
		{
			name: "full encode: query with spaces and unicode",
			input: UrlEncodeInput{
				Input:  "https://example.com/search?q=hello world&tag=" + "こんにちは",
				Action: "encode",
				Mode:   "full",
			},
			want: "https://example.com/search?q=hello+world&tag=%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF",
		},
		{
			name: "full encode: no query",
			input: UrlEncodeInput{
				Input:  "https://example.com/path",
				Action: "encode",
				Mode:   "full",
			},
			want: "https://example.com/path",
		},
		{
			name: "full decode",
			input: UrlEncodeInput{
				Input:  "https://example.com/search?q=hello+world&tag=%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF",
				Action: "decode",
				Mode:   "full",
			},
			want: "https://example.com/search?q=hello world&tag=こんにちは",
		},
	}

	tests = append(tests,
		struct {
			name      string
			input     UrlEncodeInput
			wantIsErr bool
			want      string
		}{
			name: "full decode: empty query string",
			input: UrlEncodeInput{
				Input:  "https://example.com/?",
				Action: "decode",
				Mode:   "full",
			},
			want: "https://example.com/?",
		},
		struct {
			name      string
			input     UrlEncodeInput
			wantIsErr bool
			want      string
		}{
			name: "default action and mode",
			input: UrlEncodeInput{
				Input: "x y",
			},
			want: "x+y",
		},
		struct {
			name      string
			input     UrlEncodeInput
			wantIsErr bool
			want      string
		}{
			name: "unknown action",
			input: UrlEncodeInput{
				Input:  "a",
				Action: "rot13",
				Mode:   "query",
			},
			wantIsErr: true,
		},
		struct {
			name      string
			input     UrlEncodeInput
			wantIsErr bool
			want      string
		}{
			name: "unknown mode",
			input: UrlEncodeInput{
				Input:  "a",
				Action: "encode",
				Mode:   "matrix",
			},
			wantIsErr: true,
		},
		struct {
			name      string
			input     UrlEncodeInput
			wantIsErr bool
			want      string
		}{
			name: "input exceeds size limit",
			input: UrlEncodeInput{
				Input:  strings.Repeat("a", maxURLEncodeInputBytes+1),
				Action: "encode",
				Mode:   "query",
			},
			wantIsErr: true,
		},
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[UrlEncodeInput]{Arguments: tt.input}
			result, err := urlEncodeHandler(context.Background(), nil, params)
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
			var out UrlEncodeOutput
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("parse JSON: %v", err)
			}
			if out.Result != tt.want {
				t.Errorf("result = %q, want %q", out.Result, tt.want)
			}
		})
	}
}
