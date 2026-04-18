package tools

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxURLEncodeInputBytes = 1 << 20 // 1 MB

type UrlEncodeInput struct {
	Input  string `json:"input" jsonschema:"String to encode or decode (or full URL in full mode)"`
	Action string `json:"action,omitempty" jsonschema:"encode (default) or decode"`
	Mode   string `json:"mode,omitempty" jsonschema:"query (default), path, or full"`
}

type UrlEncodeOutput struct {
	Result string `json:"result"`
}

func urlEncodeHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[UrlEncodeInput]) (*mcp.CallToolResultFor[any], error) {
	in := params.Arguments
	if in.Action == "" {
		in.Action = "encode"
	}
	if in.Mode == "" {
		in.Mode = "query"
	}

	if len(in.Input) > maxURLEncodeInputBytes {
		return toolError("input exceeds 1 MB limit"), nil
	}

	switch in.Mode {
	case "query", "path", "full":
	default:
		return toolError(fmt.Sprintf("unknown mode: %s", in.Mode)), nil
	}

	var out string
	var err error

	switch in.Action {
	case "encode":
		out, err = urlEncodeApply(in.Mode, in.Input)
	case "decode":
		out, err = urlDecodeApply(in.Mode, in.Input)
	default:
		return toolError(fmt.Sprintf("unknown action: %s", in.Action)), nil
	}

	if err != nil {
		return toolError(err.Error()), nil
	}

	return toolJSON(UrlEncodeOutput{Result: out})
}

func urlEncodeApply(mode, s string) (string, error) {
	switch mode {
	case "query":
		return url.QueryEscape(s), nil
	case "path":
		return url.PathEscape(s), nil
	case "full":
		return urlEncodeFull(s)
	default:
		return "", fmt.Errorf("unknown mode: %s", mode)
	}
}

func urlDecodeApply(mode, s string) (string, error) {
	switch mode {
	case "query":
		dec, err := url.QueryUnescape(s)
		if err != nil {
			return "", fmt.Errorf("query decode error: %w", err)
		}
		return dec, nil
	case "path":
		dec, err := url.PathUnescape(s)
		if err != nil {
			return "", fmt.Errorf("path decode error: %w", err)
		}
		return dec, nil
	case "full":
		return urlDecodeFull(s)
	default:
		return "", fmt.Errorf("unknown mode: %s", mode)
	}
}

func urlEncodeFull(input string) (string, error) {
	idx := strings.IndexByte(input, '?')
	if idx < 0 {
		return input, nil
	}
	base := input[:idx]
	rest := input[idx+1:]
	frag := ""
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		frag = rest[i:]
		rest = rest[:i]
	}
	v, err := url.ParseQuery(rest)
	if err != nil {
		return "", fmt.Errorf("parse query for full-url encode: %w", err)
	}
	return base + "?" + v.Encode() + frag, nil
}

func joinDecodedQuery(v url.Values) string {
	if len(v) == 0 {
		return ""
	}
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	first := true
	for _, k := range keys {
		for _, val := range v[k] {
			if !first {
				b.WriteByte('&')
			}
			first = false
			b.WriteString(k)
			b.WriteByte('=')
			b.WriteString(val)
		}
	}
	return b.String()
}

func urlDecodeFull(input string) (string, error) {
	idx := strings.IndexByte(input, '?')
	if idx < 0 {
		return input, nil
	}
	base := input[:idx]
	rest := input[idx+1:]
	frag := ""
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		frag = rest[i:]
		rest = rest[:i]
	}
	v, err := url.ParseQuery(rest)
	if err != nil {
		return "", fmt.Errorf("parse query for full-url decode: %w", err)
	}
	return base + "?" + joinDecodedQuery(v) + frag, nil
}

func RegisterUrlEncode(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "url_encode",
		Description: "URL encode or decode strings. Supports query, path, and full URL modes.",
	}, urlEncodeHandler)
}
