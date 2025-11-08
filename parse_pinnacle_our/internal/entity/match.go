package entity

type Event struct {
	Id          int64  `json:"id"`
	ParentId    int64  `json:"parentId"`
	IsLive      bool   `json:"isLive"`
	League      League `json:"league"`
	Teams       []Team `json:"participants"`
	Status      string `json:"status"`
	Restriction string `json:"parlayRestriction"`
	Units       string `json:"units"`
}

type League struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Sport Sport  `json:"sport"`
}

type Sport struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type Team struct {
	Name      string `json:"name"`
	Alignment string `json:"alignment"`
	State     State  `json:"state"`
}

type State struct {
	Score float64 `json:"score"`
}

type EventOdd struct {
	EventId     int64   `json:"matchupId"`
	Period      int     `json:"period"`
	Type        string  `json:"type"`
	Prices      []Price `json:"prices"`
	Status      string  `json:"status"`
	Side        string  `json:"side"`
	IsAlternate bool    `json:"isAlternate"`
}

type Price struct {
	Designation string  `json:"designation"`
	Points      float64 `json:"points"`
	Price       float64 `json:"price"`
}
