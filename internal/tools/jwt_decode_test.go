package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestDecodeJWT_KnownToken(t *testing.T) {
	t.Parallel()

	// jwt.io sample: HS256, known header/payload, signature unchanged as third segment
	const token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	out, err := decodeJWT(token)
	if err != nil {
		t.Fatalf("decodeJWT: %v", err)
	}

	if got := out.Header["alg"]; got != "HS256" {
		t.Errorf("header alg = %v, want HS256", got)
	}
	if got := out.Header["typ"]; got != "JWT" {
		t.Errorf("header typ = %v, want JWT", got)
	}

	if got := out.Payload["sub"]; got != "1234567890" {
		t.Errorf("payload sub = %v, want 1234567890", got)
	}
	if got := out.Payload["name"]; got != "John Doe" {
		t.Errorf("payload name = %v, want John Doe", got)
	}
	if got, ok := out.Payload["iat"].(float64); !ok || got != 1516239022 {
		t.Errorf("payload iat = %v (%T), want 1516239022 (float64)", out.Payload["iat"], out.Payload["iat"])
	}

	wantSig := "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
	if out.Signature != wantSig {
		t.Errorf("signature = %q, want %q", out.Signature, wantSig)
	}
}

func TestDecodeJWT_NoPadding(t *testing.T) {
	t.Parallel()

	// RawURLEncoding without padding for header/payload; minimal payload
	h := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	p := base64.RawURLEncoding.EncodeToString([]byte(`{"x":1}`))
	token := h + "." + p + ".sig"

	out, err := decodeJWT(token)
	if err != nil {
		t.Fatalf("decodeJWT: %v", err)
	}
	if out.Header["alg"] != "none" {
		t.Errorf("header alg = %v", out.Header["alg"])
	}
	if n, ok := out.Payload["x"].(float64); !ok || n != 1 {
		t.Errorf("payload x = %v", out.Payload["x"])
	}
	if out.Signature != "sig" {
		t.Errorf("signature = %q", out.Signature)
	}
}

func TestDecodeJWT_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		token   string
		wantSub string
	}{
		{
			name:    "one part",
			token:   "onlyone",
			wantSub: "3 dot-separated parts, got 1",
		},
		{
			name:    "two parts",
			token:   "a.b",
			wantSub: "3 dot-separated parts, got 2",
		},
		{
			name:    "four parts",
			token:   "a.b.c.d",
			wantSub: "3 dot-separated parts, got 4",
		},
		{
			name:    "invalid header base64",
			token:   "!!!.eyJhIjoxfQ.sig",
			wantSub: "header base64 decode:",
		},
		{
			name:    "invalid payload base64",
			token:   "eyJhIjoxfQ.!!!.sig",
			wantSub: "payload base64 decode:",
		},
		{
			name:    "header not JSON",
			token:   strings.Join([]string{
				base64.RawURLEncoding.EncodeToString([]byte("not json")),
				base64.RawURLEncoding.EncodeToString([]byte(`{}`)),
				"sig",
			}, "."),
			wantSub: "header JSON parse:",
		},
		{
			name:    "payload not JSON",
			token:   strings.Join([]string{
				base64.RawURLEncoding.EncodeToString([]byte(`{}`)),
				base64.RawURLEncoding.EncodeToString([]byte("not json")),
				"sig",
			}, "."),
			wantSub: "payload JSON parse:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := decodeJWT(tt.token)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tt.wantSub)
			}
		})
	}
}

func TestJwtDecodeHandler_ToolResult(t *testing.T) {
	t.Parallel()

	const token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	res, err := jwtDecodeHandler(context.Background(), nil, &mcp.CallToolParamsFor[JwtDecodeInput]{
		Arguments: JwtDecodeInput{Token: token},
	})
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	if res.IsError {
		t.Fatal("unexpected IsError")
	}
	if len(res.Content) != 1 {
		t.Fatalf("content len = %d", len(res.Content))
	}
	txt, ok := res.Content[0].(*mcp.TextContent)
	if !ok || txt == nil {
		t.Fatalf("content type %T", res.Content[0])
	}

	var got JwtDecodeOutput
	if err := json.Unmarshal([]byte(txt.Text), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Header["alg"] != "HS256" {
		t.Errorf("alg = %v", got.Header["alg"])
	}
	if got.Payload["sub"] != "1234567890" {
		t.Errorf("sub = %v", got.Payload["sub"])
	}
	if got.Signature != "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c" {
		t.Errorf("signature = %q", got.Signature)
	}
}

func TestJwtDecodeHandler_InvalidReturnsToolError(t *testing.T) {
	t.Parallel()

	res, err := jwtDecodeHandler(context.Background(), nil, &mcp.CallToolParamsFor[JwtDecodeInput]{
		Arguments: JwtDecodeInput{Token: "a.b"},
	})
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError")
	}
}
