package tools

import (
	"context"
	"fmt"
	"html"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxHTMLEscapeInputBytes = 1 << 20 // 1 MB

type HtmlEscapeInput struct {
	Input  string `json:"input" jsonschema:"String to escape or unescape"`
	Action string `json:"action,omitempty" jsonschema:"Action: escape or unescape"`
}

type HtmlEscapeOutput struct {
	Result string `json:"result"`
}

func htmlEscapeHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[HtmlEscapeInput]) (*mcp.CallToolResultFor[any], error) {
	input := params.Arguments
	if input.Action == "" {
		input.Action = "escape"
	}

	if len(input.Input) > maxHTMLEscapeInputBytes {
		return toolError("input exceeds 1 MB limit"), nil
	}

	var out HtmlEscapeOutput

	switch input.Action {
	case "escape":
		out.Result = html.EscapeString(input.Input)

	case "unescape":
		out.Result = html.UnescapeString(input.Input)

	default:
		return toolError(fmt.Sprintf("unknown action: %s", input.Action)), nil
	}

	return toolJSON(out)
}

func RegisterHtmlEscape(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "html_escape",
		Description: "Escape or unescape HTML special characters. Prevents XSS by encoding <, >, &, quotes.",
	}, htmlEscapeHandler)
}
