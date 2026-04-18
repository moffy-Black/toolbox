package tools

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type TimestampConvertInput struct {
	Action   string `json:"action,omitempty" jsonschema:"to_datetime (default), to_unix, or now"`
	Input    string `json:"input,omitempty" jsonschema:"Unix seconds string for to_datetime; RFC3339/ISO8601 for to_unix"`
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA timezone for local output (default: UTC)"`
}

type TimestampDatetimeOutput struct {
	UTC      string `json:"utc"`
	Local    string `json:"local"`
	Timezone string `json:"timezone"`
	Unix     int64  `json:"unix"`
}

type TimestampUnixOutput struct {
	Unix   int64  `json:"unix"`
	UnixMs int64  `json:"unix_ms"`
	Input  string `json:"input"`
}

func loadTimezone(name string) (*time.Location, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		n = "UTC"
	}
	loc, err := time.LoadLocation(n)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone: %w", err)
	}
	return loc, nil
}

func parseUnixTimestampString(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty input")
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(i, 0).UTC(), nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid unix timestamp: %w", err)
	}
	whole, frac := math.Modf(f)
	sec := int64(whole)
	nsec := int64(frac * 1e9)
	return time.Unix(sec, nsec).UTC(), nil
}

func parseFlexibleDateTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty input")
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	var lastErr error
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, s, time.UTC)
		if err == nil {
			return t.UTC(), nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return time.Time{}, fmt.Errorf("parse datetime: %w", lastErr)
	}
	return time.Time{}, fmt.Errorf("parse datetime: unknown error")
}

func formatDatetimeOut(t time.Time, loc *time.Location, tzName string) TimestampDatetimeOutput {
	return TimestampDatetimeOutput{
		UTC:      t.UTC().Format(time.RFC3339),
		Local:    t.In(loc).Format(time.RFC3339),
		Timezone: tzName,
		Unix:     t.Unix(),
	}
}

func timestampConvertHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[TimestampConvertInput]) (*mcp.CallToolResultFor[any], error) {
	in := params.Arguments
	if in.Action == "" {
		in.Action = "to_datetime"
	}

	tzName := strings.TrimSpace(in.Timezone)
	if tzName == "" {
		tzName = "UTC"
	}
	loc, err := loadTimezone(tzName)
	if err != nil {
		return toolError(err.Error()), nil
	}

	switch in.Action {
	case "to_datetime":
		t, err := parseUnixTimestampString(in.Input)
		if err != nil {
			return toolError(err.Error()), nil
		}
		return toolJSON(formatDatetimeOut(t, loc, tzName))

	case "to_unix":
		t, err := parseFlexibleDateTime(in.Input)
		if err != nil {
			return toolError(err.Error()), nil
		}
		inTrimmed := strings.TrimSpace(in.Input)
		return toolJSON(TimestampUnixOutput{
			Unix:   t.Unix(),
			UnixMs: t.UnixMilli(),
			Input:  inTrimmed,
		})

	case "now":
		t := time.Now().UTC()
		return toolJSON(formatDatetimeOut(t, loc, tzName))

	default:
		return toolError(fmt.Sprintf("unknown action: %s", in.Action)), nil
	}
}

func RegisterTimestampConvert(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "timestamp_convert",
		Description: "Convert between Unix timestamps and RFC3339/ISO8601 datetime strings. Supports timezone conversion and current time.",
	}, timestampConvertHandler)
}
