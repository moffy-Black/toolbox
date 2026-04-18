package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHtmlEscapeHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     HtmlEscapeInput
		wantIsErr bool
		check     func(t *testing.T, out HtmlEscapeOutput)
	}{
		{
			name: "escape: basic specials",
			input: HtmlEscapeInput{
				Input:  `<>&"'`,
				Action: "escape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				want := `&lt;&gt;&amp;&#34;&#39;`
				if out.Result != want {
					t.Errorf("result = %q, want %q", out.Result, want)
				}
			},
		},
		{
			name: "escape: Japanese",
			input: HtmlEscapeInput{
				Input:  "こんにちは",
				Action: "escape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				if out.Result != "こんにちは" {
					t.Errorf("result = %q, want unchanged Japanese", out.Result)
				}
			},
		},
		{
			name: "escape: XSS script",
			input: HtmlEscapeInput{
				Input:  `<script>alert('XSS')</script>`,
				Action: "escape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				want := `&lt;script&gt;alert(&#39;XSS&#39;)&lt;/script&gt;`
				if out.Result != want {
					t.Errorf("result = %q, want %q", out.Result, want)
				}
			},
		},
		{
			name: "escape: empty string",
			input: HtmlEscapeInput{
				Input:  "",
				Action: "escape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				if out.Result != "" {
					t.Errorf("result = %q, want empty", out.Result)
				}
			},
		},
		{
			name: "unescape: entities back to chars",
			input: HtmlEscapeInput{
				Input:  `&lt;&gt;&amp;&#34;&#39;`,
				Action: "unescape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				want := `<>&"'`
				if out.Result != want {
					t.Errorf("result = %q, want %q", out.Result, want)
				}
			},
		},
		{
			name: "round trip escape then unescape",
			input: HtmlEscapeInput{
				Input:  `Line1 <tag attr="val"> & 日本語`,
				Action: "escape",
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				escaped := out.Result
				unparams := &mcp.CallToolParamsFor[HtmlEscapeInput]{
					Arguments: HtmlEscapeInput{Input: escaped, Action: "unescape"},
				}
				unres, err := htmlEscapeHandler(context.Background(), nil, unparams)
				if err != nil {
					t.Fatalf("unescape: %v", err)
				}
				if unres.IsError {
					t.Fatalf("unescape tool error")
				}
				tc := unres.Content[0].(*mcp.TextContent)
				var back HtmlEscapeOutput
				if err := json.Unmarshal([]byte(tc.Text), &back); err != nil {
					t.Fatalf("parse unescape json: %v", err)
				}
				orig := `Line1 <tag attr="val"> & 日本語`
				if back.Result != orig {
					t.Errorf("round trip = %q, want %q", back.Result, orig)
				}
			},
		},
		{
			name: "default action is escape",
			input: HtmlEscapeInput{
				Input: `<b>hi</b>`,
			},
			check: func(t *testing.T, out HtmlEscapeOutput) {
				want := `&lt;b&gt;hi&lt;/b&gt;`
				if out.Result != want {
					t.Errorf("result = %q, want %q", out.Result, want)
				}
			},
		},
		{
			name: "unknown action",
			input: HtmlEscapeInput{
				Input:  "x",
				Action: "bogus",
			},
			wantIsErr: true,
		},
		{
			name: "input exceeds size limit",
			input: HtmlEscapeInput{
				Input:  strings.Repeat("a", maxHTMLEscapeInputBytes+1),
				Action: "escape",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[HtmlEscapeInput]{
				Arguments: tt.input,
			}
			result, err := htmlEscapeHandler(context.Background(), nil, params)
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

			var out HtmlEscapeOutput
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("failed to parse output JSON: %v", err)
			}

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
