package dto

type CreateDiscountRequest struct {
	Name              string `json:"name" binding:"required"`
	Description       string `json:"description"`
	PatternArgs       string `json:"pattern_args"`
	DiscountTimeframe string `json:"discount_timeframe"`
}

type UpdateDiscountRequest struct {
	Name              *string `json:"name"`
	Description       *string `json:"description"`
	PatternArgs       *string `json:"pattern_args"`
	DiscountTimeframe *string `json:"discount_timeframe"`
}
