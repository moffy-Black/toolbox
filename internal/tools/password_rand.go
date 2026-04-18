package tools

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	passwordMinLength = 1
	passwordMaxLength = 256

	lowercaseChars    = "abcdefghijklmnopqrstuvwxyz"
	uppercaseChars    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numberChars       = "0123456789"
	specialCharsChars = "!@#$%^&*()-_=+[]{}<>?"
)

type PasswordRandInput struct {
	Length       int  `json:"length" jsonschema:"Password Length"`
	Lowercase    bool `json:"lowercase,omitempty" jsonschema:"Use lowercase"`
	Uppercase    bool `json:"uppercase,omitempty" jsonschema:"Use uppercase"`
	Numbers      bool `json:"numbers,omitempty" jsonschema:"Use numbers"`
	SpecialChars bool `json:"specialChars,omitempty" jsonschema:"Use specialChars"`
}

type PasswordRandOutput struct {
	Result string `json:"result"`
}

func randChar(charset string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	if err != nil {
		return 0, err
	}
	return charset[n.Int64()], nil
}

func passwordRandHandler(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[PasswordRandInput]) (*mcp.CallToolResultFor[any], error) {
	input := params.Arguments

	if input.Length < passwordMinLength || input.Length > passwordMaxLength {
		return toolError(fmt.Sprintf("length must be between %d and %d", passwordMinLength, passwordMaxLength)), nil
	}

	if !input.Lowercase && !input.Uppercase && !input.Numbers && !input.SpecialChars {
		input.Lowercase = true
		input.Uppercase = true
		input.Numbers = true
		input.SpecialChars = true
	}

	var charsets []string
	var charset string

	if input.Lowercase {
		charsets = append(charsets, lowercaseChars)
		charset += lowercaseChars
	}
	if input.Uppercase {
		charsets = append(charsets, uppercaseChars)
		charset += uppercaseChars
	}
	if input.Numbers {
		charsets = append(charsets, numberChars)
		charset += numberChars
	}
	if input.SpecialChars {
		charsets = append(charsets, specialCharsChars)
		charset += specialCharsChars
	}

	password := make([]byte, input.Length)

	// 各文字種から最低1文字を確保（length が文字種数以上の場合のみ）
	i := 0
	if input.Length >= len(charsets) {
		for _, cs := range charsets {
			c, err := randChar(cs)
			if err != nil {
				return toolError(fmt.Sprintf("random generation failed: %v", err)), nil
			}
			password[i] = c
			i++
		}
	}

	for ; i < input.Length; i++ {
		c, err := randChar(charset)
		if err != nil {
			return toolError(fmt.Sprintf("random generation failed: %v", err)), nil
		}
		password[i] = c
	}

	// Fisher-Yates シャッフル
	for i := len(password) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return toolError(fmt.Sprintf("random generation failed: %v", err)), nil
		}
		password[i], password[j.Int64()] = password[j.Int64()], password[i]
	}

	return toolJSON(PasswordRandOutput{Result: string(password)})
}

func RegisterPasswordRand(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "password_rand",
		Description: "Generate random password strings.",
	}, passwordRandHandler)
}
