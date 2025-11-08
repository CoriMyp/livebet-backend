package entity

type RequestMatchData struct {
	Games []Game `json:"Games"`
}

type Game struct {
	ID       int64    `json:"id"`
	League   Legue    `json:"leagueInfo"`
	Teams    []Team   `json:"teams"`
	Sport    int64    `json:"sport"`
	GameInfo Info     `json:"gameInfo"`
	Markets  []Market `json:"markets"`
}

type Legue struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	MiddleName string `json:"middleName"`
	ShortName  string `json:"shortName"`
	LongTerm   bool   `json:"longTerm"`
}

type Team struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	MiddleName string `json:"middleName"`
	ShortName  string `json:"shortName"`
	TextID     int64  `json:"textId"`
}

type Info struct {
	//	Score string `json:"score"`
	Standings []Stand `json:"standings"`
}

type Stand struct {
	Score string `json:"score"`
}

type Market struct {
	ID      int64   `json:"id"`
	Type    string  `json:"text"`
	Line    float64 `json:"anchor"`
	HcpLine float64 `json:"hcAnchor"`
	Tips    []Tip   `json:"tips"`
}

type Tip struct {
	ID         int64   `json:"id"`
	Type       string  `json:"text"`
	Odds       float64 `json:"odds"`
	BetOfferId float64 `json:"oddsId"`
}
