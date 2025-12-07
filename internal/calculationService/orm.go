package calculationService

import "time"

type Calculation struct {
	ID         string    `gorm:"primaryKey" json:"id"`
	Expression string    `json:"expression"`
	Result     string    `json:"result"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CalculationRequest struct {
	Expression string `json:"expression"`
}
