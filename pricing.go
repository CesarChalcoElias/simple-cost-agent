type ModelSize string
type TokenType string
type TokenPrice float64
type PricingList map[ModelSize]map[TokenType]TokenPrice

const (
	SmallModelSize  ModelSize = "small"
	MediumModelSize ModelSize = "medium"
	LargeModelSize  ModelSize = "large"
)

const (
	TokenTypeInput  TokenType = "input"
	TokenTypeOutput TokenType = "output"
)

const 1MTokenAmount = 1000000

func NewTokenPrice(price float64, tokenAmount int) (TokenPrice, error) {

	if math.IsNaN(price) || math.IsInf(price, 0) {
		return 0, fmt.Errorf("invalid price: %v", price)
	}

	if tokenAmount <= 0 || price <= 0 {
		return 0, fmt.Errorf("invalid token amount or price")
	}

	return TokenPrice(price / float64(tokenAmount)), nil
}

var pricingList = PricingList{
	SmallModelSize: {
		TokenTypeInput:  TokenPrice(0.0001, 1MTokenAmount),
		TokenTypeOutput: TokenPrice(0.0002, 1MTokenAmount),
	},
	MediumModelSize: {
		TokenTypeInput:  TokenPrice(0.0002, 1MTokenAmount),
		TokenTypeOutput: TokenPrice(0.0004, 1MTokenAmount),
	},
	LargeModelSize: {
		TokenTypeInput:  TokenPrice(0.0004, 1MTokenAmount),
		TokenTypeOutput: TokenPrice(0.0008, 1MTokenAmount),
	},
}