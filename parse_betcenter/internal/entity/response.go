package entity

import "time"

type ResponseGame struct {
	// Get from matches
	Pid        int64  `json:"Pid"`
	LeagueName string `json:"LeagueName"`
	HomeName   string `json:"homeName"`
	AwayName   string `json:"awayName"`
	MatchId    string `json:"MatchId"`
	IsLive     bool   `json:"isLive"`

	// Get from odds
	HomeScore float64          `json:"HomeScore"`
	AwayScore float64          `json:"AwayScore"`
	Periods   []ResponsePeriod `json:"Periods"`

	// Get from config
	Source    string    `json:"Source"`
	SportName SportName `json:"SportName"`
	CreatedAt time.Time `json:"CreatedAt"`
}

type ResponsePeriod struct {
	Win1x2           Win1x2Struct            `json:"Win1x2"`
	Totals           map[string]*WinLessMore `json:"Totals"`
	Handicap         map[string]*WinHandicap `json:"Handicap"`
	FirstTeamTotals  map[string]*WinLessMore `json:"FirstTeamTotals"`
	SecondTeamTotals map[string]*WinLessMore `json:"SecondTeamTotals"`
}

type WinHandicap struct {
	Win1 float64 `json:"Win1"`
	Win2 float64 `json:"Win2"`
}

type WinLessMore struct {
	WinMore float64 `json:"WinMore"`
	WinLess float64 `json:"WinLess"`
}

type Win1x2Struct struct {
	Win1    float64 `json:"Win1"`
	WinNone float64 `json:"WinNone"`
	Win2    float64 `json:"Win2"`
}
