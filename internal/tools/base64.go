package tools

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxBase64InputBytes = 1 << 20 // 1 MB

type Base64Input struct {
	Input   string `json:"input" jsonschema:"String to encode or decode"`
	Action  string `json:"action,omitempty" jsonschema:"Action: encode or decode"`
	URLSafe bool   `json:"urlSafe,omitempty" jsonschema:"Use URL-safe Base64 (RFC 4648 section 5)"`
}

type Base64Output struct {
	Result     string `json:"result"`
	ByteLength int    `json:"byteLength"`
}

func base64Handler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[Base64Input]) (*mcp.CallToolResultFor[any], error) {
	input := params.Arguments
	if input.Action == "" {
		input.Action = "encode"
	}

	if len(input.Input) > maxBase64InputBytes {
		return toolError("input exceeds 1 MB limit"), nil
	}

	encoding := base64.StdEncoding
	if input.URLSafe {
		encoding = base64.URLEncoding
	}

	var out Base64Output

	switch input.Action {
	case "encode":
		raw := []byte(input.Input)
		out.Result = encoding.EncodeToString(raw)
		out.ByteLength = len(raw)

	case "decode":
		decoded, err := encoding.DecodeString(input.Input)
		if err != nil {
			return toolError(fmt.Sprintf("decode error: %v", err)), nil
		}
		out.Result = string(decoded)
		out.ByteLength = len(decoded)

	default:
		return toolError(fmt.Sprintf("unknown action: %s", input.Action)), nil
	}

	return toolJSON(out)
}

func RegisterBase64(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "base64_convert",
		Description: "Encode or decode Base64 strings. " +
			"Supports standard and URL-safe (RFC 4648 §5) variants.",
	}, base64Handler)
}
