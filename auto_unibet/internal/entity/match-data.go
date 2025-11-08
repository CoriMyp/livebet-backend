package entity

import "time"

type Outcome struct {
	Outcome    string  `json:"outcome"`
	ROI        float64 `json:"roi"`
	Margin     float64 `json:"margin"`
	Score1     Odd     `json:"score1"`
	Score2     Odd     `json:"score2"`
	MarketType int     `json:"marketType"`
}

type ResponseMatch struct {
	Bookmaker  string      `json:"bookmaker"`
	LeagueName string      `json:"leagueName"`
	HomeScore  float64     `json:"homeScore"`
	AwayScore  float64     `json:"awayScore"`
	HomeName   string      `json:"homeName"`
	AwayName   string      `json:"awayName"`
	MatchID    string      `json:"matchId"`
	CreatedAt  time.Time   `json:"createdAt"`
	Raw        interface{} `json:"raw"`
}

type ResponsePair struct {
	First     ResponseMatch `json:"first"`
	Second    ResponseMatch `json:"second"`
	Outcome   []Outcome     `json:"outcome"`
	SportName string        `json:"sportName"`
	IsLive    bool          `json:"isLive"`
	CreatedAt time.Time     `json:"createdAt"`
}

type PairOutcome struct {
	First     ResponseMatch `json:"first"`
	Second    ResponseMatch `json:"second"`
	Outcome   Outcome       `json:"outcome"`
	SportName string        `json:"sportName"`
	IsLive    bool          `json:"isLive"`
	CreatedAt time.Time     `json:"createdAt"`
}

type Odd struct {
	Value float64     `json:"value"`
	Raw   interface{} `json:"raw"`
}

// Calcbet strucs
type CalculatedBet struct {
	OriginalAmount float64 `json:"originalAmount"`
	AdjustedAmount float64 `json:"adjustedAmount"`
	Percentage     float64 `json:"percentage"`
}

type CalcBetResponse struct {
	UsersCount int64         `json:"usersCount"`
	CalcBet    CalculatedBet `json:"calcBet"`
}
