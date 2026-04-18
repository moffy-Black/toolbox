package tools

import (
	"context"
	"fmt"
	"regexp"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	maxRegexTextBytes   = 1 << 20 // 1 MB
	maxRegexPatternLen  = 4096
	maxRegexMatchCount  = 10_000
)

type RegexTestInput struct {
	Pattern     string `json:"pattern" jsonschema:"Regular expression pattern (Go RE2 syntax)"`
	Text        string `json:"text" jsonschema:"Text to test against"`
	Action      string `json:"action,omitempty" jsonschema:"Action: test, match, matchAll, or replace"`
	Replacement string `json:"replacement,omitempty" jsonschema:"Replacement string (for replace action only)"`
}

type RegexMatch struct {
	Match  string   `json:"match"`
	Index  int      `json:"index"`
	Groups []string `json:"groups,omitempty"`
}

type RegexTestOutput struct {
	Matches   []RegexMatch `json:"matches,omitempty"`
	Count     int          `json:"count"`
	Result    string       `json:"result,omitempty"`
	IsMatch   *bool        `json:"isMatch,omitempty"`
	Truncated bool         `json:"truncated,omitempty"`
}

func regexTestHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[RegexTestInput]) (*mcp.CallToolResultFor[any], error) {
	input := params.Arguments
	if input.Action == "" {
		input.Action = "test"
	}

	if len(input.Pattern) > maxRegexPatternLen {
		return toolError("pattern exceeds 4096 character limit"), nil
	}
	if len(input.Text) > maxRegexTextBytes {
		return toolError("text input exceeds 1 MB limit"), nil
	}

	re, err := regexp.Compile(input.Pattern)
	if err != nil {
		return toolError(fmt.Sprintf("invalid regex: %v", err)), nil
	}

	var out RegexTestOutput

	switch input.Action {
	case "test":
		matched := re.MatchString(input.Text)
		out.IsMatch = &matched

	case "match":
		loc := re.FindStringSubmatchIndex(input.Text)
		if loc != nil {
			m := buildMatch(input.Text, loc)
			out.Matches = []RegexMatch{m}
			out.Count = 1
		}

	case "matchAll":
		locs := re.FindAllStringSubmatchIndex(input.Text, maxRegexMatchCount+1)
		if len(locs) > maxRegexMatchCount {
			locs = locs[:maxRegexMatchCount]
			out.Truncated = true
		}
		for _, loc := range locs {
			out.Matches = append(out.Matches, buildMatch(input.Text, loc))
		}
		out.Count = len(out.Matches)

	case "replace":
		out.Result = re.ReplaceAllString(input.Text, input.Replacement)

	default:
		return toolError(fmt.Sprintf("unknown action: %s", input.Action)), nil
	}

	return toolJSON(out)
}

func buildMatch(text string, loc []int) RegexMatch {
	m := RegexMatch{
		Match: text[loc[0]:loc[1]],
		Index: loc[0],
	}
	for i := 2; i < len(loc); i += 2 {
		if loc[i] >= 0 {
			m.Groups = append(m.Groups, text[loc[i]:loc[i+1]])
		} else {
			m.Groups = append(m.Groups, "")
		}
	}
	return m
}

func RegisterRegexTest(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "regex_test",
		Description: "Test regular expressions against text. " +
			"Use 'test' to check if a pattern matches. " +
			"Use 'match' for the first match with groups. " +
			"Use 'matchAll' for all matches. " +
			"Use 'replace' to perform regex replacement.",
	}, regexTestHandler)
}
