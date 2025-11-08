package entity

import "time"

type ResponseEvents struct {
	Events []*Event `json:"events"`
}

type Event struct {
	BetOffers []interface{} `json:"betOffers"`
	EventInfo EventInfo     `json:"event"`
	LiveData  LiveData      `json:"liveData"`
}

type EventInfo struct {
	ID         int64     `json:"id"`
	Starts     time.Time `json:"start"`
	HomeName   string    `json:"homeName"`
	AwayName   string    `json:"awayName"`
	LeagueName string    `json:"group"`
	Path       []Path    `json:"path"`
}

type LiveData struct {
	Score Score `json:"score"`
}

type Score struct {
	Home string `json:"home"`
	Away string `json:"away"`
}

type Path struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	EnglishName string `json:"englishName"`
	TermKey     string `json:"termKey"`
}
