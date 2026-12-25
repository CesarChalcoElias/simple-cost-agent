package guardrail

import (
	"errors"
	"simple-cost-agent/internal/pricing"
	"strings"
	"testing"
)

func TestValidateUserMessage(t *testing.T) {
	tests := []struct {
		name    string
		msg     string
		wantErr error
	}{
		{
			name:    "valid message",
			msg:     "How much does 1000 tokens on small model cost?",
			wantErr: nil,
		},
		{
			name:    "empty string",
			msg:     "",
			wantErr: ErrEmptyMessage,
		},
		{
			name:    "whitespace only",
			msg:     "   \n\t  ",
			wantErr: ErrEmptyMessage,
		},
		{
			name:    "exact max rune limit",
			msg:     strings.Repeat("a", MaxMessageRunes),
			wantErr: nil,
		},
		{
			name:    "exceeds max rune limit by one",
			msg:     strings.Repeat("a", MaxMessageRunes+1),
			wantErr: ErrMessageTooLong,
		},
		{
			name:    "multi-byte utf8 runes within limit",
			msg:     strings.Repeat("á", MaxMessageRunes),
			wantErr: nil,
		},
		{
			name:    "multi-byte utf8 runes exceeding limit",
			msg:     strings.Repeat("🚀", MaxMessageRunes+1),
			wantErr: ErrMessageTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserMessage(tt.msg)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateUserMessage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCostArgs(t *testing.T) {
	tests := []struct {
		name         string
		model        pricing.ModelSize
		inputTokens  int
		outputTokens int
		wantErr      error
	}{
		{
			name:         "valid small model with positive tokens",
			model:        pricing.SmallModelSize,
			inputTokens:  1000,
			outputTokens: 500,
			wantErr:      nil,
		},
		{
			name:         "valid medium model with zero tokens",
			model:        pricing.MediumModelSize,
			inputTokens:  0,
			outputTokens: 0,
			wantErr:      nil,
		},
		{
			name:         "valid large model",
			model:        pricing.LargeModelSize,
			inputTokens:  250,
			outputTokens: 750,
			wantErr:      nil,
		},
		{
			name:         "unknown model",
			model:        pricing.ModelSize("ultra-mega"),
			inputTokens:  100,
			outputTokens: 100,
			wantErr:      ErrInvalidModel,
		},
		{
			name:         "empty model",
			model:        pricing.ModelSize(""),
			inputTokens:  100,
			outputTokens: 100,
			wantErr:      ErrInvalidModel,
		},
		{
			name:         "negative input tokens",
			model:        pricing.SmallModelSize,
			inputTokens:  -1,
			outputTokens: 100,
			wantErr:      ErrNegativeTokens,
		},
		{
			name:         "negative output tokens",
			model:        pricing.SmallModelSize,
			inputTokens:  100,
			outputTokens: -1,
			wantErr:      ErrNegativeTokens,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCostArgs(tt.model, tt.inputTokens, tt.outputTokens)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateCostArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
