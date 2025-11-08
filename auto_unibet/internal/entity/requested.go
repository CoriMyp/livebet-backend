package entity

type ApiRequest struct {
	Stake      int64
	Path       []Path
	EventID    int64
	Odds       float64
	OutcomeID  int64
	BetOfferID int64
	Criterion  Criterion
	IsLive     bool
}

type Criterion struct {
	Id             int64  `json:"id"`
	Label          string `json:"label"`
	EnglishLabel   string `json:"englishLabel"`
	Order          []int  `json:"order"`
	OccurrenceType string `json:"occurrenceType"`
	Lifetime       string `json:"lifetime"`
}

type Path struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	EnglishName string `json:"englishName"`
	TermKey     string `json:"termKey"`
}

// Login data
type LoginData struct {
	AuthToken string `json:"authtoken"`
	PlayerId  string `json:"playerId"`
}

type BearerToken struct {
	Token string `json:"token"`
}
