package parse

import (
	"livebets/parse_pinnacle_our/internal/entity"
	"livebets/shared"
	"math"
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

func fillTotals(totals map[string]*shared.WinLessMore, odd *entity.EventOdd) {
	for _, price := range odd.Prices {
		switch price.Designation {
		case "over":
			line := floatToLine(price.Points)
			totalsLine := getTotalLine(totals, line)
			totalsLine.WinMore = priceToOdd(price.Price)
		case "under":
			line := floatToLine(price.Points)
			totalsLine := getTotalLine(totals, line)
			totalsLine.WinLess = priceToOdd(price.Price)
		}
	}

}
func priceToOdd(value float64) shared.Odd {
	value = AmericanToDecimal(value)
	return shared.Odd{Value: value}
}

// AmericanToDecimal converts American odds to decimal format
func AmericanToDecimal(odds float64) float64 {
	if odds == 0 {
		return 0
	}

	var result float64
	if odds > 0 {
		result = math.Floor(((odds/100)+1)*1000) / 1000
	} else {
		result = math.Floor(((100/math.Abs(odds))+1)*1000) / 1000
	}
	return result
}

func floatToLine(value float64) string {
	if value == 0 {
		return "0.0"
	}
	line := strconv.FormatFloat(value, 'f', 2, 64)
	return strings.TrimSuffix(line, "0")
}

func getTotalLine(totals map[string]*shared.WinLessMore, line string) *shared.WinLessMore {
	totalsLine, ok := totals[line]
	if !ok {
		totalsLine = &shared.WinLessMore{}
		totals[line] = totalsLine
	}
	return totalsLine
}

func getHandicapLine(handicap map[string]*shared.WinHandicap, line string) *shared.WinHandicap {
	handicapLine, ok := handicap[line]
	if !ok {
		handicapLine = &shared.WinHandicap{}
		handicap[line] = handicapLine
	}
	return handicapLine
}
