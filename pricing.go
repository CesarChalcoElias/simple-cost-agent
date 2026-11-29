package main

import "fmt"

type ModelSize string
type CostPerMillionTokens struct {
	Input  float64
	Output float64
}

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

func GetCostPerMillionTokens(modelSize ModelSize) (CostPerMillionTokens, error) {
	cost, exists := pricingList[modelSize]
	if !exists {
		return CostPerMillionTokens{}, fmt.Errorf("invalid model size: %s", modelSize)
	}
	return cost, nil
}
