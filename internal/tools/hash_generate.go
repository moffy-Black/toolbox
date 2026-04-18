package tools

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxHashGenerateInputBytes = 1 << 20 // 1 MB

type HashGenerateInput struct {
	Input     string `json:"input" jsonschema:"String to digest"`
	Algorithm string `json:"algorithm,omitempty" jsonschema:"sha256 (default), sha1, md5, or sha512"`
	Encoding  string `json:"encoding,omitempty" jsonschema:"hex (default) or base64"`
}

type HashGenerateOutput struct {
	Algorithm string `json:"algorithm"`
	Hash      string `json:"hash"`
	Encoding  string `json:"encoding"`
}

func hashGenerateHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[HashGenerateInput]) (*mcp.CallToolResultFor[any], error) {
	in := params.Arguments
	if in.Algorithm == "" {
		in.Algorithm = "sha256"
	}
	if in.Encoding == "" {
		in.Encoding = "hex"
	}

	if len(in.Input) > maxHashGenerateInputBytes {
		return toolError("input exceeds 1 MB limit"), nil
	}

	var h hash.Hash
	switch in.Algorithm {
	case "sha256":
		h = sha256.New()
	case "sha1":
		h = sha1.New()
	case "md5":
		h = md5.New()
	case "sha512":
		h = sha512.New()
	default:
		return toolError(fmt.Sprintf("unknown algorithm: %s", in.Algorithm)), nil
	}

	h.Write([]byte(in.Input))
	sum := h.Sum(nil)

	var digest string
	switch in.Encoding {
	case "hex":
		digest = hex.EncodeToString(sum)
	case "base64":
		digest = base64.StdEncoding.EncodeToString(sum)
	default:
		return toolError(fmt.Sprintf("unknown encoding: %s", in.Encoding)), nil
	}

	return toolJSON(HashGenerateOutput{
		Algorithm: in.Algorithm,
		Hash:      digest,
		Encoding:  in.Encoding,
	})
}

func RegisterHashGenerate(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "hash_generate",
		Description: "Generate hash digests (SHA-256, SHA-1, SHA-512, MD5). Returns hex or base64 encoded hash.",
	}, hashGenerateHandler)
}
