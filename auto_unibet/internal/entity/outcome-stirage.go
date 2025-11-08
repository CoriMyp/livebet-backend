package entity

import "time"

type OutcomeObserve struct {
	Outcome     Outcome   `json:"outcome"`
	IsPositive  bool      `json:"isPositive"`
	PositivedAt time.Time `json:"positivedAt"`
	CreatedAt   time.Time `json:"createdAt"`
}
