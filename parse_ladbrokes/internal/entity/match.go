package entity

import "time"

type EventsData struct {
	Code        int64  `json:"code"`
	Description string `json:"description"`
	Result      Result `json:"result"`
}

type MatchData struct {
	Code        int64  `json:"code"`
	Description string `json:"description"`
	Result      Event  `json:"result"`
}

type PreMatchData struct {
	Code        int64          `json:"code"`
	Description string         `json:"description"`
	Result      PreMatchResult `json:"result"`
}

type PreMatchResult struct {
	GroupList []PreMatchGroup `json:"dataGroupList"`
}
type PreMatchGroup struct {
	Date      int64   `json:"date"`
	EventList []Event `json:"itemList"`
}

type Result struct {
	SportList []SportItem `json:"itemList"`
}

type SportItem struct {
	SportId   int64    `json:"disciplineCode"`
	SportName string   `json:"discipline"`
	EventList []*Event `json:"itemList"`
}

type Event struct {
	EventInfo      EventInfo      `json:"eventInfo"`
	BetGroupList   []BetGroup     `json:"betGroupList"`
	BreadCrumbInfo BreadCrumbInfo `json:"breadCrumbInfo"`
	SendTime       time.Time
}

type EventInfo struct {
	ID            int64  `json:"eventCode"`
	SportId       int64  `json:"disciplineCode"`
	SportName     string `json:"disciplineDescription"`
	LeagueName    string `json:"meetingDescription"`
	LeagueCountry string `json:"countryDescription"`
	HomeTeam      Team   `json:"teamHome"`
	AwayTeam      Team   `json:"teamAway"`
}

type BreadCrumbInfo struct {
	FullUrl string `json:"fullUrl"`
}

type Team struct {
	Name  string `json:"description"`
	Score string `json:"score"`
}

type BetGroup struct {
	BetName      string     `json:"betDescription"`
	OddGroupList []OddGroup `json:"oddGroupList"`
}

type OddGroup struct {
	BetId     int64  `json:"betId"`
	GroupName string `json:"oddGroupDescription"`
	OddName   string `json:"alternativeDescription"`
	OddLine   string `json:"additionalDescription"`
	OddList   []Odd  `json:"oddList"`
}

type Odd struct {
	Caption  string  `json:"boxTitle"`
	OddValue float64 `json:"oddValue"`
}
