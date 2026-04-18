package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type JwtDecodeInput struct {
	Token string `json:"token" jsonschema:"JWT string (header.payload.signature)"`
}

type JwtDecodeOutput struct {
	Header    map[string]any `json:"header"`
	Payload   map[string]any `json:"payload"`
	Signature string         `json:"signature"`
}

func jwtDecodeHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[JwtDecodeInput]) (*mcp.CallToolResultFor[any], error) {
	in := params.Arguments

	out, err := decodeJWT(in.Token)
	if err != nil {
		return toolError(err.Error()), nil
	}

	return toolJSON(out)
}

func decodeJWT(token string) (JwtDecodeOutput, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return JwtDecodeOutput{}, fmt.Errorf("JWT must have 3 dot-separated parts, got %d", len(parts))
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return JwtDecodeOutput{}, fmt.Errorf("header base64 decode: %v", err)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return JwtDecodeOutput{}, fmt.Errorf("payload base64 decode: %v", err)
	}

	var header map[string]any
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return JwtDecodeOutput{}, fmt.Errorf("header JSON parse: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return JwtDecodeOutput{}, fmt.Errorf("payload JSON parse: %v", err)
	}

	return JwtDecodeOutput{
		Header:    header,
		Payload:   payload,
		Signature: parts[2],
	}, nil
}

func RegisterJwtDecode(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "jwt_decode",
		Description: "Decode JWT tokens without verification. Splits header, payload, and signature.",
	}, jwtDecodeHandler)
}
