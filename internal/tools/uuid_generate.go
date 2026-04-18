package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UuidGenerateInput struct {
	Count     *int `json:"count,omitempty" jsonschema:"Number of UUIDs (default 1, max 100)"`
	Uppercase bool `json:"uppercase,omitempty" jsonschema:"Output uppercase hex"`
}

type UuidGenerateOutput struct {
	UUIDs []string `json:"uuids"`
}

func uuidV4String(uppercase bool) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b[:])
	s := h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
	if uppercase {
		s = strings.ToUpper(s)
	}
	return s, nil
}

func uuidGenerateHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[UuidGenerateInput]) (*mcp.CallToolResultFor[any], error) {
	in := params.Arguments
	n := 1
	if in.Count != nil {
		n = *in.Count
	}
	if n <= 0 || n > 100 {
		return toolError(fmt.Sprintf("count must be between 1 and 100, got %d", n)), nil
	}

	uuids := make([]string, n)
	for i := 0; i < n; i++ {
		u, err := uuidV4String(in.Uppercase)
		if err != nil {
			return toolError(fmt.Sprintf("rand error: %v", err)), nil
		}
		uuids[i] = u
	}
	return toolJSON(UuidGenerateOutput{UUIDs: uuids})
}

func RegisterUuidGenerate(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "uuid_generate",
		Description: "Generate UUID v4 (random). Supports batch generation up to 100.",
	}, uuidGenerateHandler)
}
