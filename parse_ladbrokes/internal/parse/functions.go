package parse

import (
	"livebets/parse_ladbrokes/internal/entity"
	"livebets/shared"
	"strconv"
	"strings"
)

// Periods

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

// Win1x2

func fillWin1x2(win1x2 *shared.Win1x2Struct, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		fillWin1x2Struct(win1x2, oddGroup.OddList)
	}
}

func fillTennisWin1x2(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) == 5 { // GroupName = "Set 2"
			setNumber := oddGroup.GroupName[4] - 48 // "Set 2" -> 2
			if setNumber > 0 && setNumber <= 5 {
				*periods = matchHas(int(setNumber), *periods)
				win1x2Pointer := &(*periods)[setNumber].Win1x2
				fillWin1x2Struct(win1x2Pointer, oddGroup.OddList)
			}
		}
	}
}

func fillTennisGameWin1x2(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 8 { // GroupName = "S4 Game 11"
			setNumber := oddGroup.GroupName[1] - 48 // "S4 Game 11" -> 4
			if setNumber > 0 && setNumber <= 5 {
				*periods = matchHas(int(setNumber), *periods)
				gameNumber := oddGroup.GroupName[8:] // GroupName[8:] "S4 Game 11" -> "11"
				win1x2Pointer := &shared.Win1x2Struct{}
				fillWin1x2Struct(win1x2Pointer, oddGroup.OddList)
				(*periods)[setNumber].Games[gameNumber] = win1x2Pointer
			}
		}
	}
}

func fillWin1x2Struct(win1x2 *shared.Win1x2Struct, odds []entity.Odd) {
	for _, odd := range odds {
		switch odd.Caption {
		case "1":
			win1x2.Win1.Value = odd.OddValue / 100.
		case "X":
			win1x2.WinNone.Value = odd.OddValue / 100.
		case "2":
			win1x2.Win2.Value = odd.OddValue / 100.
		}
	}

}

// Totals

func fillTotals(totals map[string]*shared.WinLessMore, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		fillTotalsMap(totals, oddGroup.OddList, oddGroup.GroupName)
	}
}

func fillTotalsMap(totals map[string]*shared.WinLessMore, odds []entity.Odd, line string) {
	for _, odd := range odds {
		if _, ok := totals[line]; !ok {
			totals[line] = &shared.WinLessMore{}
		}
		if odd.Caption == "OVER" || odd.Caption == "Over" {
			totals[line].WinMore.Value = odd.OddValue / 100.
		} else {
			totals[line].WinLess.Value = odd.OddValue / 100.
		}
	}
}

func fillFootballHalvesTotals(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 12 { // GroupName = "1 Half : 0.5 Goals"
			periodNumber := oddGroup.GroupName[0] - 48 // "1 Half : 0.5 Goals" -> 1
			if periodNumber > 0 && periodNumber <= 2 {
				fillTotalsMap((*periods)[periodNumber].Totals, oddGroup.OddList, oddGroup.GroupName[9:12]) // GroupName[9:12] "1 Half : 0.5 Goals5" -> "0.5"
			}
		}
	}
}

func fillFootballTeamTotals(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 12 { // GroupName = "Team 1 : 1.5 Goals"
			teamNumber := oddGroup.GroupName[5] - 48 // "Team 1 : 1.5 Goals" -> 1
			if teamNumber == 1 {
				fillTotalsMap((*periods)[0].FirstTeamTotals, oddGroup.OddList, oddGroup.GroupName[9:12]) // GroupName[9:12] "1 Half : 0.5 Goals5" -> "0.5"
			} else if teamNumber == 2 {
				fillTotalsMap((*periods)[0].SecondTeamTotals, oddGroup.OddList, oddGroup.GroupName[9:12]) // GroupName[9:12] "1 Half : 0.5 Goals5" -> "0.5"
			}
		}
	}
}

func fillFootballHalvesTeamTotals(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 20 { // GroupName = "TEAM 2 HALF 1 : 0,5 GOALS"
			periodNumber := oddGroup.GroupName[12] - 48 // "TEAM 2 HALF 1 : 0,5 GOALS" -> 1
			if periodNumber > 0 && periodNumber <= 2 {
				teamNumber := oddGroup.GroupName[5] - 48                         // "TEAM 2 HALF 1 : 0,5 GOALS" -> 2
				lineStr := oddGroup.GroupName[16:20]                             // // GroupName[16:20] "TEAM 2 HALF 1 : 0,5 GOALS" -> "0,5 " (last symbol is blank, for goals > 9)
				line := strings.TrimSpace(strings.Replace(lineStr, ",", ".", 1)) // ""0,5 " -> "0.5"
				if teamNumber == 1 {
					fillTotalsMap((*periods)[periodNumber].FirstTeamTotals, oddGroup.OddList, line)
				} else if teamNumber == 2 {
					fillTotalsMap((*periods)[periodNumber].SecondTeamTotals, oddGroup.OddList, line)
				}
			}
		}
	}
}

func fillTennisSetTotals(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 9 { // GroupName = "Set 3: 9.5"
			setNumber := oddGroup.GroupName[4] - 48 // "Set 3: 9.5" -> 3
			if setNumber > 0 && setNumber <= 5 {
				*periods = matchHas(int(setNumber), *periods)
				fillTotalsMap((*periods)[setNumber].Totals, oddGroup.OddList, oddGroup.GroupName[7:]) // GroupName[7:] "Set 3: 9.5" -> "9.5"
			}
		}
	}
}

func fillTennisTeamTotals(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 15 { // GroupName = "PLAYER 1 : 12.5 GAMES"
			teamNumber := oddGroup.GroupName[7] - 48 // "PLAYER 1 : 12.5 GAMES" -> 1
			if teamNumber == 1 {
				fillTotalsMap((*periods)[0].FirstTeamTotals, oddGroup.OddList, oddGroup.GroupName[11:15]) // GroupName[11:15] "PLAYER 1 : 12.5 GAMES" -> "12.5"
			} else if teamNumber == 2 {
				fillTotalsMap((*periods)[0].SecondTeamTotals, oddGroup.OddList, oddGroup.GroupName[11:15]) // GroupName[11:15] "PLAYER 1 : 12.5 GAMES" -> "12.5"
			}
		}
	}
}

// Handicap

func fillFootballHandicap(handicap map[string]*shared.WinHandicap, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		score := oddGroup.GroupName
		scores := strings.Split(score, ":")
		if len(scores) != 2 {
			continue
		}
		score1, _ := strconv.ParseFloat(scores[0], 64)
		score2, _ := strconv.ParseFloat(scores[1], 64)

		for _, odd := range oddGroup.OddList {
			switch odd.Caption {
			case "1":
				scoreLine := (score1 - score2) - 0.5
				line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
				if _, ok := handicap[line]; !ok {
					handicap[line] = &shared.WinHandicap{}
				}
				handicap[line].Win1.Value = max(odd.OddValue/100., handicap[line].Win1.Value)
			case "2":
				scoreLine := (score2 - score1) - 0.5
				line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
				if _, ok := handicap[line]; !ok {
					handicap[line] = &shared.WinHandicap{}
				}
				handicap[line].Win2.Value = max(odd.OddValue/100., handicap[line].Win2.Value)
			}
		}
	}
}

func fillFootballRestOfTheMatch(handicap map[string]*shared.WinHandicap, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		score := oddGroup.GroupName // "(1 - 2)"
		scoreLen := len(score)
		if scoreLen < 7 {
			continue
		}

		scores := strings.Split(score[1:scoreLen-1], "-") // "(1 - 2)" => {"1 "," 2"}
		fillFootballRestOfTheMatchHandicap(handicap, oddGroup.OddList, scores)
	}
}

func fillFootballRestOfTheMatchHandicap(handicap map[string]*shared.WinHandicap, oddList []entity.Odd, scores []string) {
	if len(scores) != 2 {
		return
	}

	score1, _ := strconv.ParseFloat(strings.TrimSpace(scores[0]), 64)
	score2, _ := strconv.ParseFloat(strings.TrimSpace(scores[1]), 64)

	for _, odd := range oddList {
		switch odd.Caption {
		case "1":
			scoreLine := (score2 - score1) - 0.5
			line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
			if _, ok := handicap[line]; !ok {
				handicap[line] = &shared.WinHandicap{}
			}
			handicap[line].Win1.Value = max(odd.OddValue/100., handicap[line].Win1.Value)
		case "2":
			scoreLine := (score1 - score2) - 0.5
			line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
			if _, ok := handicap[line]; !ok {
				handicap[line] = &shared.WinHandicap{}
			}
			handicap[line].Win2.Value = max(odd.OddValue/100., handicap[line].Win2.Value)
		}
	}
}

func fillFootballRestOfTheHalf(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) < 10 { // GroupName = "1 H : 0-0 "
			continue
		}

		periodNumber := oddGroup.GroupName[0] - 48 // "1 H : 0-0 " -> 1
		if periodNumber < 1 || periodNumber > 2 {
			continue
		}

		score := oddGroup.GroupName[6:] // "1 H : 0-0 " -> "0-0 "
		scoreLen := len(score)
		if scoreLen < 4 {
			continue
		}
		scores := strings.Split(score[:scoreLen-1], "-") // "0-0 " => {"0","0"}

		fillFootballRestOfTheMatchHandicap((*periods)[periodNumber].Handicap, oddGroup.OddList, scores)
	}
}

func fillFootballDoubleChance(handicap map[string]*shared.WinHandicap, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		fillFootballDoubleChanceMap(handicap, oddGroup.OddList)
	}
}

func fillFootballDoubleChanceHalves(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 5 { // GroupName = "Half 1"
			periodNumber := oddGroup.GroupName[5] - 48 // "Half 1" -> 1
			if periodNumber > 0 && periodNumber <= 2 {
				fillFootballDoubleChanceMap((*periods)[periodNumber].Handicap, oddGroup.OddList)
			}
		}
	}
}

func fillFootballDoubleChanceMap(handicap map[string]*shared.WinHandicap, odds []entity.Odd) {
	line := "0.5"
	if _, ok := handicap[line]; !ok {
		handicap[line] = &shared.WinHandicap{}
	}
	for _, odd := range odds {
		switch odd.Caption {
		case "1X":
			handicap[line].Win1.Value = max(odd.OddValue/100., handicap[line].Win1.Value)
		case "X2":
			handicap[line].Win2.Value = max(odd.OddValue/100., handicap[line].Win2.Value)
		}
	}
}

func fillFootballDrawNoBet(handicap map[string]*shared.WinHandicap, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		fillFootballDrawNoBetMap(handicap, oddGroup.OddList)
	}
}

func fillFootballDrawNoBetMap(handicap map[string]*shared.WinHandicap, odds []entity.Odd) {
	line := "0.0"
	if _, ok := handicap[line]; !ok {
		handicap[line] = &shared.WinHandicap{}
	}
	for _, odd := range odds {
		switch odd.Caption {
		case "1":
			handicap[line].Win1.Value = max(odd.OddValue/100., handicap[line].Win1.Value)
		case "2":
			handicap[line].Win2.Value = max(odd.OddValue/100., handicap[line].Win2.Value)
		}
	}

}

func fillFootballDrawNoBetHalves(periods *[]shared.PeriodData, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		if len(oddGroup.GroupName) > 5 { // GroupName = "1 HALF"
			periodNumber := oddGroup.GroupName[0] - 48 // "1 HALF" -> 1
			if periodNumber > 0 && periodNumber <= 2 {
				fillFootballDrawNoBetMap((*periods)[periodNumber].Handicap, oddGroup.OddList)
			}
		}
	}
}

func fillTennisHandicap(handicap map[string]*shared.WinHandicap, oddGroupList []entity.OddGroup) {
	for _, oddGroup := range oddGroupList {
		caption := oddGroup.GroupName // "(Player 2) -3.5"
		if len(caption) < 15 {
			return
		}
		// "(Player 2) -3.5"  -> '-'
		// "(Player 2) + 3.5" -> '+'
		signSymbol := caption[11]

		lineWin1 := ""
		lineWin2 := ""
		if signSymbol == '-' {
			line := caption[12:] // "(Player 2) -2.5" -> "2.5"
			lineWin1 = line
			lineWin2 = "-" + line
		} else if signSymbol == '+' {
			line := caption[13:] // "(Player 2) + 3.5" -> "3.5"
			lineWin1 = "-" + line
			lineWin2 = line
		}

		for _, odd := range oddGroup.OddList {
			switch odd.Caption {
			case "1":
				if _, ok := handicap[lineWin1]; !ok {
					handicap[lineWin1] = &shared.WinHandicap{}
				}
				handicap[lineWin1].Win1.Value = odd.OddValue / 100.
			case "2":
				if _, ok := handicap[lineWin2]; !ok {
					handicap[lineWin2] = &shared.WinHandicap{}
				}
				handicap[lineWin2].Win2.Value = odd.OddValue / 100.
			}
		}
	}
}
