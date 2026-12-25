package pricing

import "testing"

func TestGetCostPerMillionTokens(t *testing.T) {
	tests := []struct {
		modelSize ModelSize
		expected  CostPerMillionTokens
		expectErr bool
	}{
		{SmallModelSize, CostPerMillionTokens{Input: 0.25, Output: 1.00}, false},
		{MediumModelSize, CostPerMillionTokens{Input: 2.50, Output: 10.0}, false},
		{LargeModelSize, CostPerMillionTokens{Input: 15.0, Output: 60.0}, false},
		{"invalid", CostPerMillionTokens{}, true},
	}

	for _, test := range tests {
		result, err := GetCostPerMillionTokens(test.modelSize)
		if (err != nil) != test.expectErr {
			t.Errorf("GetCostPerMillionTokens(%s) unexpected error status: got %v, want error? %v", test.modelSize, err, test.expectErr)
			continue
		}
		if !test.expectErr && (result != test.expected) {
			t.Errorf("GetCostPerMillionTokens(%s) = %v; want %v", test.modelSize, result, test.expected)
		}
	}
}

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		modelSize    ModelSize
		inputTokens  int
		outputTokens int
		expected     CostBreakdown
		expectErr    bool
	}{
		{SmallModelSize, 1_000_000, 1_000_000, CostBreakdown{InputCost: 0.25, OutputCost: 1.00, TotalCost: 1.25, Currency: "USD"}, false},
		{MediumModelSize, 2_000_000, 3_000_000, CostBreakdown{InputCost: 5.00, OutputCost: 30.00, TotalCost: 35.00, Currency: "USD"}, false},
		{LargeModelSize, 5_000_000, 10_000_000, CostBreakdown{InputCost: 75.00, OutputCost: 600.00, TotalCost: 675.00, Currency: "USD"}, false},
		{"invalid", 1_000_000, 1_000_000, CostBreakdown{}, true},
		{SmallModelSize, -1_000_000, 1_000_000, CostBreakdown{}, true},
		{SmallModelSize, 1_000_000, -1_000_000, CostBreakdown{}, true},
		{SmallModelSize, -1_000_000, -1_000_000, CostBreakdown{}, true},
		{MediumModelSize, 0, 1_000_000, CostBreakdown{InputCost: 0.00, OutputCost: 10.00, TotalCost: 10.00, Currency: "USD"}, false},
		{MediumModelSize, 1_000_000, 0, CostBreakdown{InputCost: 2.50, OutputCost: 0.00, TotalCost: 2.50, Currency: "USD"}, false},
		{LargeModelSize, 0, 0, CostBreakdown{InputCost: 0.00, OutputCost: 0.00, TotalCost: 0.00, Currency: "USD"}, false},
	}

	for _, test := range tests {
		result, err := CalculateCost(test.modelSize, test.inputTokens, test.outputTokens)
		if (err != nil) != test.expectErr {
			t.Errorf("CalculateCost(%s, %d, %d) unexpected error status: got %v, want error? %v", test.modelSize, test.inputTokens, test.outputTokens, err, test.expectErr)
			continue
		}
		if !test.expectErr && (result != test.expected) {
			t.Errorf("CalculateCost(%s, %d, %d) = %v; want %v", test.modelSize, test.inputTokens, test.outputTokens, result, test.expected)
		}
	}
}
