package guardrail

import (
	"errors"
	"simple-cost-agent/internal/pricing"
	"strings"
	"unicode/utf8"
)

const MaxMessageRunes = 2000

var (
	ErrEmptyMessage   = errors.New("message cannot be empty")
	ErrMessageTooLong = errors.New("message exceeds maximum length")
	ErrInvalidModel   = errors.New("invalid model size")
	ErrNegativeTokens = errors.New("token counts cannot be negative")
)

func ValidateUserMessage(msg string) error {
	if strings.TrimSpace(msg) == "" {
		return ErrEmptyMessage
	}
	if utf8.RuneCountInString(msg) > MaxMessageRunes {
		return ErrMessageTooLong
	}
	return nil
}

func ValidateCostArgs(model pricing.ModelSize, inputTokens, outputTokens int) error {
	_, err := pricing.GetCostPerMillionTokens(model)
	if err != nil {
		return ErrInvalidModel
	}
	if inputTokens < 0 || outputTokens < 0 {
		return ErrNegativeTokens
	}
	return nil
}
