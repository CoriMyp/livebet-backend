package entity

type RequestedOdds struct {
	BetOffers []BetOffer `json:"betOffers"`
}

type EventOdds struct {
	EventId   int64
	BetOffers []BetOffer
}

type BetOffer struct {
	Criterion     Criterion `json:"criterion"`
	Outcomes      []Outcome `json:"outcomes"`
	CashOutStatus string    `json:"cashOutStatus"`
}

type Criterion struct {
	Id             int64  `json:"id"`
	Label          string `json:"label"`
	EnglishLabel   string `json:"englishLabel"`
	Order          []int  `json:"order"`
	OccurrenceType string `json:"occurrenceType"`
	Lifetime       string `json:"lifetime"`
}

type Outcome struct {
	Type string `json:"type"`
	Line int    `json:"line"`
	Odds int    `json:"odds"`

	EngLabel    string `json:"englishLabel"`
	Label       string `json:"label"`
	Participant string `json:"participant"`
	Status      string `json:"status"`
	Id          int64  `json:"id"`
	BetOfferId  int64  `json:"betOfferId"`
}
