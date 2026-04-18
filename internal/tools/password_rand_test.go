package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func callPasswordRand(t *testing.T, input PasswordRandInput) (*mcp.CallToolResultFor[any], PasswordRandOutput) {
	t.Helper()
	params := &mcp.CallToolParamsFor[PasswordRandInput]{Arguments: input}
	result, err := passwordRandHandler(context.Background(), nil, params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		return result, PasswordRandOutput{}
	}

	tc, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}

	var out PasswordRandOutput
	if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
		t.Fatalf("failed to parse output JSON: %v", err)
	}
	return result, out
}

func containsAny(s, chars string) bool {
	return strings.ContainsAny(s, chars)
}

func onlyContains(s, allowed string) bool {
	for _, c := range s {
		if !strings.ContainsRune(allowed, c) {
			return false
		}
	}
	return true
}

func TestPasswordRandHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     PasswordRandInput
		wantIsErr bool
		check     func(t *testing.T, out PasswordRandOutput)
	}{
		{
			name:  "defaults: all charsets enabled when none specified",
			input: PasswordRandInput{Length: 32},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 32 {
					t.Errorf("len = %d, want 32", len(out.Result))
				}
				allChars := lowercaseChars + uppercaseChars + numberChars + specialCharsChars
				if !onlyContains(out.Result, allChars) {
					t.Errorf("password contains characters outside the allowed set: %q", out.Result)
				}
			},
		},
		{
			name:  "lowercase only",
			input: PasswordRandInput{Length: 20, Lowercase: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 20 {
					t.Errorf("len = %d, want 20", len(out.Result))
				}
				if !onlyContains(out.Result, lowercaseChars) {
					t.Errorf("expected only lowercase, got %q", out.Result)
				}
			},
		},
		{
			name:  "uppercase only",
			input: PasswordRandInput{Length: 20, Uppercase: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if !onlyContains(out.Result, uppercaseChars) {
					t.Errorf("expected only uppercase, got %q", out.Result)
				}
			},
		},
		{
			name:  "numbers only",
			input: PasswordRandInput{Length: 20, Numbers: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if !onlyContains(out.Result, numberChars) {
					t.Errorf("expected only numbers, got %q", out.Result)
				}
			},
		},
		{
			name:  "special chars only",
			input: PasswordRandInput{Length: 20, SpecialChars: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if !onlyContains(out.Result, specialCharsChars) {
					t.Errorf("expected only special chars, got %q", out.Result)
				}
			},
		},
		{
			name:  "all charsets: each type present",
			input: PasswordRandInput{Length: 64, Lowercase: true, Uppercase: true, Numbers: true, SpecialChars: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 64 {
					t.Errorf("len = %d, want 64", len(out.Result))
				}
				if !containsAny(out.Result, lowercaseChars) {
					t.Errorf("expected at least one lowercase char in %q", out.Result)
				}
				if !containsAny(out.Result, uppercaseChars) {
					t.Errorf("expected at least one uppercase char in %q", out.Result)
				}
				if !containsAny(out.Result, numberChars) {
					t.Errorf("expected at least one number in %q", out.Result)
				}
				if !containsAny(out.Result, specialCharsChars) {
					t.Errorf("expected at least one special char in %q", out.Result)
				}
			},
		},
		{
			name:  "two charsets: each type present",
			input: PasswordRandInput{Length: 32, Lowercase: true, Numbers: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				allowed := lowercaseChars + numberChars
				if !onlyContains(out.Result, allowed) {
					t.Errorf("password contains chars outside lowercase+numbers: %q", out.Result)
				}
				if !containsAny(out.Result, lowercaseChars) {
					t.Errorf("expected at least one lowercase char")
				}
				if !containsAny(out.Result, numberChars) {
					t.Errorf("expected at least one number")
				}
			},
		},
		{
			name:  "minimum length 1",
			input: PasswordRandInput{Length: 1, Lowercase: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 1 {
					t.Errorf("len = %d, want 1", len(out.Result))
				}
			},
		},
		{
			name:  "maximum length 256",
			input: PasswordRandInput{Length: 256, Lowercase: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 256 {
					t.Errorf("len = %d, want 256", len(out.Result))
				}
			},
		},
		{
			name:      "length 0 returns error",
			input:     PasswordRandInput{Length: 0, Lowercase: true},
			wantIsErr: true,
		},
		{
			name:      "negative length returns error",
			input:     PasswordRandInput{Length: -1, Lowercase: true},
			wantIsErr: true,
		},
		{
			name:      "length over max returns error",
			input:     PasswordRandInput{Length: 257, Lowercase: true},
			wantIsErr: true,
		},
		{
			name:  "length shorter than charset count: still works",
			input: PasswordRandInput{Length: 2, Lowercase: true, Uppercase: true, Numbers: true, SpecialChars: true},
			check: func(t *testing.T, out PasswordRandOutput) {
				if len(out.Result) != 2 {
					t.Errorf("len = %d, want 2", len(out.Result))
				}
				allChars := lowercaseChars + uppercaseChars + numberChars + specialCharsChars
				if !onlyContains(out.Result, allChars) {
					t.Errorf("password contains chars outside allowed set: %q", out.Result)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, out := callPasswordRand(t, tt.input)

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

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestPasswordRandHandler_Uniqueness(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		_, out := callPasswordRand(t, PasswordRandInput{Length: 32})
		seen[out.Result] = struct{}{}
	}
	if len(seen) < 99 {
		t.Errorf("generated %d unique passwords out of 100, expected near 100", len(seen))
	}
}
