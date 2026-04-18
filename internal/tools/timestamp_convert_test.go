package tools

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestTimestampConvertHandler(t *testing.T) {
	// 2023-01-01 00:00:00 UTC
	const unix2023 = int64(1672531200)

	tests := []struct {
		name      string
		input     TimestampConvertInput
		wantIsErr bool
		checkJSON func(t *testing.T, raw string)
	}{
		{
			name: "to_datetime: int string UTC",
			input: TimestampConvertInput{
				Action:   "to_datetime",
				Input:    "1672531200",
				Timezone: "UTC",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampDatetimeOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				if out.UTC != "2023-01-01T00:00:00Z" {
					t.Errorf("utc = %q, want 2023-01-01T00:00:00Z", out.UTC)
				}
				if out.Local != "2023-01-01T00:00:00Z" {
					t.Errorf("local = %q, want 2023-01-01T00:00:00Z", out.Local)
				}
				if out.Timezone != "UTC" {
					t.Errorf("timezone = %q, want UTC", out.Timezone)
				}
				if out.Unix != unix2023 {
					t.Errorf("unix = %d, want %d", out.Unix, unix2023)
				}
			},
		},
		{
			name: "to_datetime: default action",
			input: TimestampConvertInput{
				Input: "1672531200",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampDatetimeOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				if out.UTC != "2023-01-01T00:00:00Z" {
					t.Errorf("utc = %q", out.UTC)
				}
				if out.Timezone != "UTC" {
					t.Errorf("timezone = %q, want UTC", out.Timezone)
				}
			},
		},
		{
			name: "to_datetime: Asia/Tokyo",
			input: TimestampConvertInput{
				Action:   "to_datetime",
				Input:    "1672531200",
				Timezone: "Asia/Tokyo",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampDatetimeOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				if out.UTC != "2023-01-01T00:00:00Z" {
					t.Errorf("utc = %q", out.UTC)
				}
				if out.Local != "2023-01-01T09:00:00+09:00" {
					t.Errorf("local = %q, want 2023-01-01T09:00:00+09:00", out.Local)
				}
				if out.Timezone != "Asia/Tokyo" {
					t.Errorf("timezone = %q", out.Timezone)
				}
				if out.Unix != unix2023 {
					t.Errorf("unix = %d", out.Unix)
				}
			},
		},
		{
			name: "to_datetime: float string",
			input: TimestampConvertInput{
				Action: "to_datetime",
				Input:  "1672531200.5",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampDatetimeOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				wantUTC := time.Unix(1672531200, 500000000).UTC().Format(time.RFC3339)
				if out.UTC != wantUTC {
					t.Errorf("utc = %q, want %q", out.UTC, wantUTC)
				}
			},
		},
		{
			name: "to_unix: RFC3339 Z",
			input: TimestampConvertInput{
				Action: "to_unix",
				Input:  "2023-01-01T00:00:00Z",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampUnixOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				if out.Unix != unix2023 {
					t.Errorf("unix = %d", out.Unix)
				}
				if out.UnixMs != unix2023*1000 {
					t.Errorf("unix_ms = %d", out.UnixMs)
				}
				if out.Input != "2023-01-01T00:00:00Z" {
					t.Errorf("input = %q", out.Input)
				}
			},
		},
		{
			name: "to_unix: date only UTC",
			input: TimestampConvertInput{
				Action: "to_unix",
				Input:  "2023-01-01",
			},
			checkJSON: func(t *testing.T, raw string) {
				var out TimestampUnixOutput
				if err := json.Unmarshal([]byte(raw), &out); err != nil {
					t.Fatal(err)
				}
				if out.Unix != unix2023 {
					t.Errorf("unix = %d, want %d", out.Unix, unix2023)
				}
			},
		},
		{
			name: "to_datetime: empty input",
			input: TimestampConvertInput{
				Action: "to_datetime",
				Input:  "",
			},
			wantIsErr: true,
		},
		{
			name: "to_datetime: invalid unix",
			input: TimestampConvertInput{
				Action: "to_datetime",
				Input:  "abc",
			},
			wantIsErr: true,
		},
		{
			name: "to_unix: invalid datetime",
			input: TimestampConvertInput{
				Action: "to_unix",
				Input:  "not-a-date",
			},
			wantIsErr: true,
		},
		{
			name: "unknown action",
			input: TimestampConvertInput{
				Action: "invalid_action",
				Input:  "1672531200",
			},
			wantIsErr: true,
		},
		{
			name: "invalid timezone",
			input: TimestampConvertInput{
				Action:   "to_datetime",
				Input:    "1672531200",
				Timezone: "Not/A_Real_Zone",
			},
			wantIsErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &mcp.CallToolParamsFor[TimestampConvertInput]{
				Arguments: tt.input,
			}
			result, err := timestampConvertHandler(context.Background(), nil, params)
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

			if tt.checkJSON != nil {
				tt.checkJSON(t, tc.Text)
			}
		})
	}
}

func TestTimestampConvertHandler_now(t *testing.T) {
	before := time.Now().UTC()
	params := &mcp.CallToolParamsFor[TimestampConvertInput]{
		Arguments: TimestampConvertInput{
			Action:   "now",
			Timezone: "Asia/Tokyo",
		},
	}
	result, err := timestampConvertHandler(context.Background(), nil, params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		tc := result.Content[0].(*mcp.TextContent)
		t.Fatalf("tool error: %s", tc.Text)
	}
	tc := result.Content[0].(*mcp.TextContent)
	var out TimestampDatetimeOutput
	if err := json.Unmarshal([]byte(tc.Text), &out); err != nil {
		t.Fatal(err)
	}
	after := time.Now().UTC()

	tParsed, err := time.Parse(time.RFC3339, out.UTC)
	if err != nil {
		t.Fatalf("parse utc: %v", err)
	}
	if tParsed.Before(before.Add(-2*time.Second)) || tParsed.After(after.Add(2*time.Second)) {
		t.Fatalf("now utc out of range: %v not in [%v, %v]", tParsed, before, after)
	}
	if out.Timezone != "Asia/Tokyo" {
		t.Errorf("timezone = %q", out.Timezone)
	}
	_, err = time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
}
