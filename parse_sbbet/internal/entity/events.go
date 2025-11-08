package entity

type SportId int32

const (
	FootballId SportId = 10
	TennisId   SportId = 13
)

type PushData struct {
	Push Channel `json:"push"`
}

type Channel struct {
	Channel string `json:"channel"`
	Pub     Pub    `json:"pub"`
}

type Pub struct {
	Data   Data  `json:"data"`
	Offset int64 `json:"offset"`
}

type Data struct {
	Event  *Event  `json:"message"`
	Type   string  `json:"type"`
	SentAt float32 `json:"sent_at"`
}

type Event struct {
	EventUid   string `json:"e_id"`
	EventName  string `json:"e_n"`
	EventES    int64  `json:"e_s"`
	Language   string `json:"a"`
	Land       int    `json:"l"`
	LeagueId   int32  `json:"c"`
	LeagueName string
	SportId    SportId `json:"s"`
	Odds       []*Odd  `json:"odds"`
	Code       string  `json:"code"`
	T          string  `json:"t"`
	Ot         string  `json:"o_t"`
	Il         bool    `json:"i_l"`
	D          bool    `json:"d"`
	N          string  `json:"n"`
	Sl         string  `json:"s_l"`
	Sa         bool    `json:"s_a"`
	P          string  `json:"p"`
	Id         int64   `json:"exe"` // Id from tracker.exefeed.com
	Pa         string  `json:"pa"`
	Pas        int64   `json:"pas"`
	B_Id       string  `json:"b_id"`
	B_S_Id     string  `json:"b_s_id"`
	Score      Score   `json:"r"`
}

type Score struct {
	CurrentPoint CurrentPoint `json:"c_p"`
	CurrentScore CurrentScore `json:"c_r"`
	LongResults  LongResults  `json:"l_r_s"`
}

type CurrentPoint struct {
	N string `json:"N"`
	T Ms     `json:"T"`
}

type Ms struct {
	M string `json:"M"`
	S string `json:"S"`
}
type CurrentScore struct {
	G string `json:"G"`
}

type LongResults struct {
	FH Pn `json:"FH"`
	SH Pn `json:"SH"`
	P1 Pn `json:"P1"`
}

type Pn struct {
	Pn string `json:"PN"`
	G  string `json:"G"`
}

type Odd struct {
	BetId     int32   `json:"o"`
	Value     float64 `json:"v"`
	TypeId    int64   `json:"m"`
	Line      string  `json:"l"`
	OddStatus int64   `json:"oddStatus"`
	Id        int64   `json:"id"`
	Result    string  `json:"r"`
}

type LeagueInfo struct {
	LeagueName string
	SportId    SportId
}
