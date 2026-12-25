package pricing

import "fmt"

type ModelSize string

const (
	SmallModelSize  ModelSize = "small"
	MediumModelSize ModelSize = "medium"
	LargeModelSize  ModelSize = "large"
)

var pricingList = map[ModelSize]CostPerMillionTokens{
	SmallModelSize: {
		Input:  0.25,
		Output: 1.00,
	},
	MediumModelSize: {
		Input:  2.50,
		Output: 10.0,
	},
	LargeModelSize: {
		Input:  15.0,
		Output: 60.0,
	},
}

type CostPerMillionTokens struct {
	Input  float64
	Output float64
}

type CostBreakdown struct {
	InputCost  float64
	OutputCost float64
	TotalCost  float64
	Currency   string
}

func GetCostPerMillionTokens(modelSize ModelSize) (CostPerMillionTokens, error) {
	cost, exists := pricingList[modelSize]
	if !exists {
		return CostPerMillionTokens{}, fmt.Errorf("invalid model size: %s", modelSize)
	}
	return cost, nil
}

func CalculateCost(modelSize ModelSize, inputTokens, outputTokens int) (CostBreakdown, error) {
	costPerMillion, err := GetCostPerMillionTokens(modelSize)
	if err != nil {
		return CostBreakdown{}, err
	}

	if inputTokens < 0 || outputTokens < 0 {
		return CostBreakdown{}, fmt.Errorf("token counts cannot be negative")
	}

	inputCost := (float64(inputTokens) / 1_000_000) * costPerMillion.Input
	outputCost := (float64(outputTokens) / 1_000_000) * costPerMillion.Output

	totalCost := inputCost + outputCost
	return CostBreakdown{
		InputCost:  inputCost,
		OutputCost: outputCost,
		TotalCost:  totalCost,
		Currency:   "USD",
	}, nil
}
