package parse

import (
	"livebets/parse_unibet/internal/entity"
	"livebets/shared"
	"strconv"
	"strings"
)

func matchHas(number int, periods []shared.PeriodData) []shared.PeriodData {

	if number < len(periods) {
		return periods
	}

	for i := len(periods); i <= number; i++ {
		newPeriod := shared.PeriodData{
			Games:            make(map[string]*shared.Win1x2Struct),
			Totals:           make(map[string]*shared.WinLessMore),
			Handicap:         make(map[string]*shared.WinHandicap),
			FirstTeamTotals:  make(map[string]*shared.WinLessMore),
			SecondTeamTotals: make(map[string]*shared.WinLessMore),
		}

		periods = append(periods, newPeriod)
	}

	return periods
}

func fillWin1x2(betOffer entity.BetOffer) (win1x2 shared.Win1x2Struct) {
	for i, outcome := range betOffer.Outcomes {
		odd := createOddFromBetOffer(betOffer, i)
		switch outcome.Type {
		case "OT_ONE":
			win1x2.Win1 = odd
		case "OT_CROSS":
			win1x2.WinNone = odd
		case "OT_TWO":
			win1x2.Win2 = odd
		}
	}
	return win1x2
}

func fillTotals(totals map[string]*shared.WinLessMore, betOffer entity.BetOffer) {
	winLessMore := &shared.WinLessMore{}
	for i, outcome := range betOffer.Outcomes {
		odd := createOddFromBetOffer(betOffer, i)
		switch outcome.Type {
		case "OT_OVER":
			winLessMore.WinMore = odd
		case "OT_UNDER":
			winLessMore.WinLess = odd
		}
	}
	totalLine := normalizeLine(betOffer.Outcomes[0].Line) // Outcomes[0].Line = Outcomes[1].Line
	totals[totalLine] = winLessMore
}

func fillHandicap(handicap map[string]*shared.WinHandicap, betOffer entity.BetOffer) {
	for i, outcome := range betOffer.Outcomes {
		handicapLine := normalizeLine(outcome.Line)
		odd := createOddFromBetOffer(betOffer, i)
		switch outcome.Type {
		case "OT_ONE":
			handicap[handicapLine] = &shared.WinHandicap{Win1: odd}
		case "OT_TWO":
			handicap[handicapLine] = &shared.WinHandicap{Win2: odd}
		}
	}
}

func fillDrawNoBet(handicap map[string]*shared.WinHandicap, betOffer entity.BetOffer) {
	line := "0.0"
	winHandicap := &shared.WinHandicap{}
	for i, outcome := range betOffer.Outcomes {
		odd := createOddFromBetOffer(betOffer, i)
		switch outcome.Type {
		case "OT_ONE":
			winHandicap.Win1 = odd
		case "OT_TWO":
			winHandicap.Win2 = odd
		}
	}
	handicap[line] = winHandicap
}

func fillDoubleChance(handicap map[string]*shared.WinHandicap, betOffer entity.BetOffer) {
	line := "0.5"
	winHandicap := &shared.WinHandicap{}
	for i, outcome := range betOffer.Outcomes {
		odd := createOddFromBetOffer(betOffer, i)
		switch outcome.Type {
		case "OT_ONE_OR_CROSS":
			winHandicap.Win1 = odd
		case "OT_CROSS_OR_TWO":
			winHandicap.Win2 = odd
		}
	}
	handicap[line] = winHandicap
}

func footballIndividualTotalPeriod(label string, team string) int {
	labelSplit := strings.Split(label, " - ")
	lowerLabel := normalizeFootballTeam(labelSplit[0])
	team = normalizeFootballTeam(team)
	if lowerLabel != team {
		return -1 // No team in label
	}
	if len(labelSplit) == 1 { // Only team in label. label = "FK Rostov"
		return Match
	} else if len(labelSplit) == 2 { // Label has half information. label = "FK Rostov - 1st Half"
		return footballPeriod(labelSplit[1])
	}
	return -1
}

func footballPeriod(label string) int {
	if len(label) == 0 {
		return Match
	}

	label = strings.TrimPrefix(label, " - ")
	if period, ok := footballMappings[label]; ok {
		return period
	}
	return -1
}

func tennisSetN(label string) int {
	if len(label) == 0 {
		return Match
	}
	label = strings.TrimPrefix(label, " - ")
	if setN, ok := tennisMappings[label]; ok {
		return setN
	}
	return -1
}

func tennisIndividualTotalSetN(label string, team string) int {
	labelSplit := strings.Split(label, " - ")
	normLabel := normalizeTennisTeam(labelSplit[0])
	normTeam := normalizeTennisTeam(team)
	if normLabel != normTeam {
		return -1 // No team in label
	}
	if len(labelSplit) == 1 { // Only team in label. label = "Dolehide, C/Krawczyk, D"
		return Match
	}
	if len(labelSplit) == 2 { // Label has period information. label = "Le Mans BC - Including Overtime"
		periodInfo := labelSplit[1] // "Including Overtime" or "Quarter 1"
		if period, ok := basketballMappings[periodInfo]; ok {
			return period
		}
	}
	return -1
}

func basketballIndividualTotalPeriod(label string, team string) int {
	labelSplit := strings.Split(label, " - ")
	normLabel := normalizeBasketballTeam(labelSplit[0])
	team = normalizeBasketballTeam(team)
	if normLabel != team {
		return -1 // No team in label
	}
	if len(labelSplit) == 2 { // Label has period information. label = "Le Mans BC - Including Overtime"
		periodInfo := labelSplit[1] // "Including Overtime" or "Quarter 1"
		if period, ok := basketballMappings[periodInfo]; ok {
			return period
		}
	}
	return -1
}

func createOddFromBetOffer(betOffer entity.BetOffer, i int) shared.Odd {
	return shared.Odd{
		Value: float64(betOffer.Outcomes[i].Odds) / 1000,
		Raw: entity.OddsRaw{
			Criterion:  betOffer.Criterion,
			Id:         betOffer.Outcomes[i].Id,
			BetOfferId: betOffer.Outcomes[i].BetOfferId,
		},
	}
}

func normalizeLine(line int) string {
	return strconv.FormatFloat(float64(line)/1000, 'f', 1, 64)
}
