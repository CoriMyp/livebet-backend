package parse

import (
	"fmt"
	"livebets/parse_sbbet/internal/entity"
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
func fillFootballWin1x2(win1x2 *shared.Win1x2Struct, betId int32, value float64) {
	switch betId {
	case 1, 7:
		win1x2.Win1.Value = value
	case 2, 8:
		win1x2.WinNone.Value = value
	case 3, 9:
		win1x2.Win2.Value = value
	}
}

func fillTennisWin1x2(win1x2 *shared.Win1x2Struct, betId int32, value float64) {
	switch betId {
	case 881, 883, 885, 887, 889:
		win1x2.Win1.Value = value
	case 882, 884, 886, 888, 890:
		win1x2.Win2.Value = value
	}
}

// Totals

func fillFootballTotals(totals map[string]*shared.WinLessMore, betId int32, value float64) {
	switch betId {
	case 36, 37, 38, 39, 40: // Коэффициенты на "больше" матч
		line := fmt.Sprintf("%d.5", betId-36)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinMore.Value = value

	case 42, 43, 44, 45, 46: // Коэффициенты на "меньше" матч
		line := fmt.Sprintf("%d.5", betId-42)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinLess.Value = value

	case 66, 67, 68, 69: // Коэффициенты на "больше" первый период
		line := fmt.Sprintf("%d.5", betId-66)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinMore.Value = value

	case 70: // Коэффициенты на "меньше" первый период
		line := fmt.Sprintf("%d.5", betId-70)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinLess.Value = value

	case 72, 73: // Коэффициенты на "меньше" первый период
		line := fmt.Sprintf("%d.5", betId-71)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinLess.Value = value

	}
}

func fillFootballTeamTotals(totals map[string]*shared.WinLessMore, betId int32, value float64) {
	switch betId {
	case 109, 110, 111: // Индивидуальные коэффициенты на "больше" FirstTeamTotals
		line := fmt.Sprintf("%d.5", betId-109)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinMore.Value = value

	case 144, 145, 146: // Индивидуальные коэффициенты на "больше" SecondTeamTotals
		line := fmt.Sprintf("%d.5", betId-144)
		totalsLine := getTotalLine(totals, line)
		totalsLine.WinMore.Value = value
	}
}

func fillTotalsMap(totals map[string]*shared.WinLessMore, betId int32, value float64, line string) {
	totalsLine, ok := totals[line]
	if !ok {
		totalsLine = &shared.WinLessMore{
			WinLess: shared.Odd{Value: 1.},
			WinMore: shared.Odd{Value: 1.},
		}
		totals[line] = totalsLine
	}

	switch betId {
	case 895, 897, 899, 901, 903, 911, 913: // Tennis match(895), Set1(897), Set2(899), Set3(901), Set4(903) and FirstTeam(911), SecondTeam(913)
		totalsLine.WinLess.Value = value
	case 896, 898, 900, 902, 904, 912, 914: // Tennis match(896), Set1(898), . . .
		totalsLine.WinMore.Value = value
	}
}

// Handicap

func fillHandicap(handicap map[string]*shared.WinHandicap, betId int32, value float64, line string) {
	handicapLine := getHandicapLine(handicap, line)

	switch betId {
	case 893:
		handicapLine = getHandicapLine(handicap, line)
		handicapLine.Win1.Value = max(value, handicapLine.Win1.Value)

	case 894:
		// Меняем знак line
		if strings.HasPrefix(line, "-") {
			line = strings.TrimLeft(line, "-")
		} else {
			line = "-" + line
		}
		handicapLine = getHandicapLine(handicap, line)
		handicapLine.Win2.Value = max(value, handicapLine.Win2.Value)
	}
}

func fillFootballDoubleChance(handicap map[string]*shared.WinHandicap, betId int32, value float64) {
	line := "0.5"
	handicapLine := getHandicapLine(handicap, line)

	switch betId {
	case 4:
		handicapLine.Win1.Value = max(value, handicapLine.Win1.Value)
	case 6:
		handicapLine.Win2.Value = max(value, handicapLine.Win2.Value)
	}
}

func fillFootballDrawNoBet(handicap map[string]*shared.WinHandicap, odd *entity.Odd) {
	line := "0.0"
	handicapLine := getHandicapLine(handicap, line)

	switch odd.BetId {
	case 1:
		handicapLine.Win1.Value = max(odd.Value, handicapLine.Win1.Value)
	case 3:
		handicapLine.Win2.Value = max(odd.Value, handicapLine.Win2.Value)
	}
}

func getTotalLine(handicap map[string]*shared.WinLessMore, line string) *shared.WinLessMore {
	handicapLine, ok := handicap[line]
	if !ok {
		handicapLine = &shared.WinLessMore{}
		handicap[line] = handicapLine
	}
	return handicapLine
}

func getHandicapLine(handicap map[string]*shared.WinHandicap, line string) *shared.WinHandicap {
	handicapLine, ok := handicap[line]
	if !ok {
		handicapLine = &shared.WinHandicap{}
		handicap[line] = handicapLine
	}
	return handicapLine
}

func fillFootballRestOfTheMatch(handicap map[string]*shared.WinHandicap, betId int32, value float64, result string) {
	scores := strings.Split(result, "-")
	if len(scores) != 2 {
		return
	}

	score1, _ := strconv.ParseFloat(scores[0], 64)
	score2, _ := strconv.ParseFloat(scores[1], 64)

	switch betId {
	case 429, 435:
		scoreLine := (score2 - score1) - 0.5
		line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
		handicapLine := getHandicapLine(handicap, line)
		handicapLine.Win1.Value = max(value, handicapLine.Win1.Value)
	case 431, 437:
		scoreLine := (score1 - score2) - 0.5
		line := strconv.FormatFloat(scoreLine, 'f', 1, 64)
		handicapLine := getHandicapLine(handicap, line)
		handicapLine.Win2.Value = max(value, handicapLine.Win2.Value)
	}
}
