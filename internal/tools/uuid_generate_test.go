package tools

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	uuidLooseLowerRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	uuidLooseUpperRE = regexp.MustCompile(`^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$`)
)

func assertUUIDv4Bits(t *testing.T, u string) {
	t.Helper()
	if len(u) != 36 {
		t.Fatalf("invalid uuid length: %q len=%d", u, len(u))
	}
	if u[14] != '4' {
		t.Errorf("version nibble at index 14 = %q, want '4'", u[14])
	}
	switch u[19] {
	case '8', '9', 'a', 'b', 'A', 'B':
	default:
		t.Errorf("variant nibble at index 19 = %q, want 8, 9, a, or b (RFC 4122)", u[19])
	}
}

func TestUuidGenerateHandler(t *testing.T) {
	tests := []struct {
		name      string
		input     UuidGenerateInput
		wantIsErr bool
		check     func(t *testing.T, out UuidGenerateOutput)
	}{
		{
			name:  "defaults: single lowercase v4",
			input: UuidGenerateInput{},
			check: func(t *testing.T, out UuidGenerateOutput) {
				if len(out.UUIDs) != 1 {
					t.Fatalf("len(uuids) = %d, want 1", len(out.UUIDs))
				}
				u := out.UUIDs[0]
				if !uuidLooseLowerRE.MatchString(u) {
					t.Errorf("uuid %q does not match lowercase hex pattern", u)
				}
				assertUUIDv4Bits(t, u)
			},
		},
		{
			name: "uppercase",
			input: UuidGenerateInput{
				Uppercase: true,
			},
			check: func(t *testing.T, out UuidGenerateOutput) {
				if len(out.UUIDs) != 1 {
					t.Fatalf("len(uuids) = %d, want 1", len(out.UUIDs))
				}
				u := out.UUIDs[0]
				if !uuidLooseUpperRE.MatchString(u) {
					t.Errorf("uuid %q does not match uppercase hex pattern", u)
				}
				assertUUIDv4Bits(t, u)
			},
		},
		{
			name: "count 5: distinct uuids",
			input: UuidGenerateInput{
				Count: ptr(5),
			},
			check: func(t *testing.T, out UuidGenerateOutput) {
				if len(out.UUIDs) != 5 {
					t.Fatalf("len(uuids) = %d, want 5", len(out.UUIDs))
				}
				seen := make(map[string]struct{}, 5)
				for _, u := range out.UUIDs {
					if !uuidLooseLowerRE.MatchString(u) {
						t.Errorf("uuid %q does not match lowercase hex pattern", u)
					}
					assertUUIDv4Bits(t, u)
					seen[u] = struct{}{}
				}
				if len(seen) != 5 {
					t.Errorf("got %d unique uuids, want 5", len(seen))
				}
			},
		},
		{
			name: "explicit count 1",
			input: UuidGenerateInput{
				Count: ptr(1),
			},
			check: func(t *testing.T, out UuidGenerateOutput) {
				if len(out.UUIDs) != 1 {
					t.Fatalf("len(uuids) = %d, want 1", len(out.UUIDs))
				}
				u := out.UUIDs[0]
				if !uuidLooseLowerRE.MatchString(u) {
					t.Errorf("uuid %q does not match lowercase hex pattern", u)
				}
				assertUUIDv4Bits(t, u)
			},
		},
		{
			name: "count 100 boundary ok",
			input: UuidGenerateInput{
				Count: ptr(100),
			},
			check: func(t *testing.T, out UuidGenerateOutput) {
				if len(out.UUIDs) != 100 {
					t.Fatalf("len(uuids) = %d, want 100", len(out.UUIDs))
				}
				for _, u := range out.UUIDs {
					if !uuidLooseLowerRE.MatchString(u) {
						t.Errorf("uuid %q does not match lowercase hex pattern", u)
					}
					assertUUIDv4Bits(t, u)
				}
			},
		},
		{
			name: "count zero",
			input: UuidGenerateInput{
				Count: ptr(0),
			},
			wantIsErr: true,
		},
		{
			name: "count negative",
			input: UuidGenerateInput{
				Count: ptr(-1),
			},
			wantIsErr: true,
		},
		{
			name: "count over max",
			input: UuidGenerateInput{
				Count: ptr(101),
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[UuidGenerateInput]{
				Arguments: tt.input,
			}
			result, err := uuidGenerateHandler(context.Background(), nil, params)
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

			var out UuidGenerateOutput
			if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
				t.Fatalf("failed to parse output JSON: %v", err)
			}

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func ptr(n int) *int {
	return &n
}
