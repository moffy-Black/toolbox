package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const helloWorld = "Hello, World!"

func TestHashGenerateHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     HashGenerateInput
		wantIsErr bool
		check     func(t *testing.T, out HashGenerateOutput)
	}{
		{
			name: "md5 hex: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "md5",
				Encoding:  "hex",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "65a8e27d8879283831b664bd8b7f0ad4" {
					t.Errorf("hash = %q, want %q", out.Hash, "65a8e27d8879283831b664bd8b7f0ad4")
				}
				assertMeta(t, out, "md5", "hex")
			},
		},
		{
			name: "sha1 hex: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha1",
				Encoding:  "hex",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "0a0a9f2a6772942557ab5355d76af442f8f65e01" {
					t.Errorf("hash = %q, want %q", out.Hash, "0a0a9f2a6772942557ab5355d76af442f8f65e01")
				}
				assertMeta(t, out, "sha1", "hex")
			},
		},
		{
			name: "sha256 hex: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha256",
				Encoding:  "hex",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f" {
					t.Errorf("hash = %q, want %q", out.Hash, "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f")
				}
				assertMeta(t, out, "sha256", "hex")
			},
		},
		{
			name: "sha512 hex: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha512",
				Encoding:  "hex",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				want := "374d794a95cdcfd8b35993185fef9ba368f160d8daf432d08ba9f1ed1e5abe6cc69291e0fa2fe0006a52570ef18c19def4e617c33ce52ef0a6e5fbe318cb0387"
				if out.Hash != want {
					t.Errorf("hash = %q, want %q", out.Hash, want)
				}
				assertMeta(t, out, "sha512", "hex")
			},
		},
		{
			name: "md5 base64: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "md5",
				Encoding:  "base64",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "ZajifYh5KDgxtmS9i38K1A==" {
					t.Errorf("hash = %q, want %q", out.Hash, "ZajifYh5KDgxtmS9i38K1A==")
				}
				assertMeta(t, out, "md5", "base64")
			},
		},
		{
			name: "sha1 base64: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha1",
				Encoding:  "base64",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "CgqfKmdylCVXq1NV12r0Qvj2XgE=" {
					t.Errorf("hash = %q, want %q", out.Hash, "CgqfKmdylCVXq1NV12r0Qvj2XgE=")
				}
				assertMeta(t, out, "sha1", "base64")
			},
		},
		{
			name: "sha256 base64: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha256",
				Encoding:  "base64",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "3/1gIbsr1bCvZ2KQgJ7DpTGR3YHH9wpLKGiKNiGCmG8=" {
					t.Errorf("hash = %q, want %q", out.Hash, "3/1gIbsr1bCvZ2KQgJ7DpTGR3YHH9wpLKGiKNiGCmG8=")
				}
				assertMeta(t, out, "sha256", "base64")
			},
		},
		{
			name: "sha512 base64: Hello, World!",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha512",
				Encoding:  "base64",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				want := "N015SpXNz9izWZMYX++bo2jxYNja9DLQi6nx7R5avmzGkpHg+i/gAGpSVw7xjBne9OYXwzzlLvCm5fvjGMsDhw=="
				if out.Hash != want {
					t.Errorf("hash = %q, want %q", out.Hash, want)
				}
				assertMeta(t, out, "sha512", "base64")
			},
		},
		{
			name: "defaults: sha256 hex",
			input: HashGenerateInput{
				Input: helloWorld,
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f" {
					t.Errorf("hash = %q, want default sha256 hex", out.Hash)
				}
				assertMeta(t, out, "sha256", "hex")
			},
		},
		{
			name: "empty string md5 hex",
			input: HashGenerateInput{
				Input:     "",
				Algorithm: "md5",
				Encoding:  "hex",
			},
			check: func(t *testing.T, out HashGenerateOutput) {
				if out.Hash != "d41d8cd98f00b204e9800998ecf8427e" {
					t.Errorf("hash = %q, want %q", out.Hash, "d41d8cd98f00b204e9800998ecf8427e")
				}
				assertMeta(t, out, "md5", "hex")
			},
		},
		{
			name: "unknown algorithm",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "blake2b",
				Encoding:  "hex",
			},
			wantIsErr: true,
		},
		{
			name: "unknown encoding",
			input: HashGenerateInput{
				Input:     helloWorld,
				Algorithm: "sha256",
				Encoding:  "raw",
			},
			wantIsErr: true,
		},
		{
			name: "input exceeds size limit",
			input: HashGenerateInput{
				Input:     strings.Repeat("a", maxHashGenerateInputBytes+1),
				Algorithm: "sha256",
				Encoding:  "hex",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[HashGenerateInput]{
				Arguments: tt.input,
			}
			result, err := hashGenerateHandler(context.Background(), nil, params)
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

			var out HashGenerateOutput
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("failed to parse output JSON: %v", err)
			}

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func assertMeta(t *testing.T, out HashGenerateOutput, algorithm, encoding string) {
	t.Helper()
	if out.Algorithm != algorithm {
		t.Errorf("algorithm = %q, want %q", out.Algorithm, algorithm)
	}
	if out.Encoding != encoding {
		t.Errorf("encoding = %q, want %q", out.Encoding, encoding)
	}
}
