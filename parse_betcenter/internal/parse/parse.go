package parse

import (
	"fmt"
	"livebets/parse_betcenter/internal/entity"
	"strconv"
	"strings"
	"time"
)

func BetcenterToResponseGame(game entity.Game) *entity.ResponseGame {
	resGame := &entity.ResponseGame{
		Pid:        game.ID,
		LeagueName: game.League.Name,
		HomeName:   game.Teams[0].Name,
		AwayName:   game.Teams[1].Name,
		MatchId:    fmt.Sprintf("%d", game.ID),
		IsLive:     true,
	}

	homeScore, _ := strconv.ParseFloat(game.GameInfo.Standings[0].Score, 64)
	awayScore, _ := strconv.ParseFloat(game.GameInfo.Standings[1].Score, 64)
	resGame.HomeScore = homeScore
	resGame.AwayScore = awayScore

	periods := make([]entity.ResponsePeriod, 0, 3)
	// periods[0] - общий результат матча
	// periods[1] - первый период матча
	// periods[2] - второй период матча
	periods = matchHas(2, periods)

	for _, market := range game.Markets {

		switch market.Type {
		case "Who will win the match?": // 1X2
			fillWin1x2(&periods[0].Win1x2, market.Tips)

		case "Who will win the 1st half?", // Football 1st time 1X2
			"Who will win the 1st set?": // Tennis SET1
			fillWin1x2(&periods[1].Win1x2, market.Tips)

		case "Who will win the second half?", // Football 2nd time 1X2
			"Who will win the 2nd set?": // Tennis SET2
			fillWin1x2(&periods[2].Win1x2, market.Tips)

		case "Who will win the 3rd set?": // Tennis SET3
			periods = matchHas(3, periods)
			fillWin1x2(&periods[3].Win1x2, market.Tips)

		case "Who will win the 4th set?": // Tennis SET4
			periods = matchHas(4, periods)
			fillWin1x2(&periods[4].Win1x2, market.Tips)

		case "Who will win the 5th set?": // Tennis SET5
			periods = matchHas(5, periods)
			fillWin1x2(&periods[5].Win1x2, market.Tips)

		}

		if strings.HasPrefix(market.Type, "Over + / Under -") {
			if !strings.HasSuffix(market.Type, ")") {
				fillTotals(periods[0].Totals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(1st half)") {
				fillTotals(periods[1].Totals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(2nd half)") {
				fillTotals(periods[2].Totals, market.Tips, market.Line)
			}
		}

		if strings.HasPrefix(market.Type, "Home Team Goals Over + / Under -") {
			if !strings.HasSuffix(market.Type, ")") {
				fillTotals(periods[0].FirstTeamTotals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(1st half)") {
				fillTotals(periods[1].FirstTeamTotals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(2nd half)") {
				fillTotals(periods[2].FirstTeamTotals, market.Tips, market.Line)
			}
		}

		if strings.HasPrefix(market.Type, "Away Team Over + / Under -") {
			if !strings.HasSuffix(market.Type, ")") {
				fillTotals(periods[0].SecondTeamTotals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(1st half)") {
				fillTotals(periods[1].SecondTeamTotals, market.Tips, market.Line)
			}

			if strings.HasSuffix(market.Type, "(2nd half)") {
				fillTotals(periods[2].SecondTeamTotals, market.Tips, market.Line)
			}
		}

	}

	resGame.Periods = periods

	sportName := entity.SportSoccer // Football
	switch game.Sport {
	case 1: // Football
	case 2: // Tennis
		sportName = entity.SportTennis
	}

	// Add config data
	resGame.SportName = sportName
	resGame.CreatedAt = time.Now()
	resGame.Source = entity.ParserName

	return resGame
}

func matchHas(number int, periods []entity.ResponsePeriod) []entity.ResponsePeriod {

	if number < len(periods) {
		return periods
	}

	for i := len(periods); i <= number; i++ {
		newPeriod := entity.ResponsePeriod{
			Totals:           make(map[string]*entity.WinLessMore),
			Handicap:         make(map[string]*entity.WinHandicap),
			FirstTeamTotals:  make(map[string]*entity.WinLessMore),
			SecondTeamTotals: make(map[string]*entity.WinLessMore),
		}

		periods = append(periods, newPeriod)
	}

	return periods
}

func fillWin1x2(win1x2 *entity.Win1x2Struct, tips []entity.Tip) {
	for _, tip := range tips {
		switch tip.Type {
		case "1":
			win1x2.Win1 = tip.Odds / 100.
		case "X":
			win1x2.WinNone = tip.Odds / 100.
		case "2":
			win1x2.Win2 = tip.Odds / 100.
		}
	}
}

func fillTotals(totals map[string]*entity.WinLessMore, tips []entity.Tip, floatLine float64) {
	line := strconv.FormatFloat(floatLine, 'f', -1, 64)
	for _, tip := range tips {
		if _, ok := totals[line]; !ok {
			totals[line] = &entity.WinLessMore{}
		}
		if strings.HasSuffix(tip.Type, "+") {
			totals[line].WinMore = tip.Odds / 100.
		} else {
			totals[line].WinLess = tip.Odds / 100.
		}
	}
}

func fillHandicap(handicap map[string]*entity.WinHandicap, tips []entity.Tip) {

	for _, tip := range tips {
		lineValue, _ := strconv.ParseFloat(tip.Type, 64)
		switch tip.Type {
		case "1":
			line := strconv.FormatFloat(lineValue-0.5, 'f', -1, 64)
			if _, ok := handicap[line]; !ok {
				handicap[line] = &entity.WinHandicap{}
			}
			handicap[line].Win1 = tip.Odds / 100.
		case "2":
			line := strconv.FormatFloat((-1*lineValue)-0.5, 'f', -1, 64)
			if _, ok := handicap[line]; !ok {
				handicap[line] = &entity.WinHandicap{}
			}
			handicap[line].Win2 = tip.Odds / 100.
		}
	}
}
