package parse

import (
	"fmt"
	"livebets/parse_unibet/internal/entity"
	"livebets/shared"
	"strings"
)

func Football(resGame *shared.GameData, event *entity.EventOdds) *shared.GameData {
	periods := make([]shared.PeriodData, 0, 3)
	// periods[0] - общий результат матча
	// periods[1] - первый тайм
	// periods[2] - второй тайм
	periods = matchHas(2, periods)

	for _, betOffer := range event.BetOffers {
		label := betOffer.Criterion.EnglishLabel

		// 1X2
		if period, ok := footballMappings[label]; ok {
			periods[period].Win1x2 = fillWin1x2(betOffer)
			continue
		}

		// Totals
		if period, ok := totalsMappings[label]; ok {
			fillTotals(periods[period].Totals, betOffer)
			continue
		}

		// Individual Totals
		if strings.HasPrefix(label, "Total Goals by ") {
			trimLabel := strings.TrimPrefix(label, "Total Goals by ")
			if period := footballIndividualTotalPeriod(trimLabel, resGame.HomeName); period >= 0 {
				fillTotals(periods[period].FirstTeamTotals, betOffer)
				continue
			}
			if period := footballIndividualTotalPeriod(trimLabel, resGame.AwayName); period >= 0 {
				fillTotals(periods[period].SecondTeamTotals, betOffer)
				continue
			}
		}

		// Handicap
		if period, ok := handicapMappings[label]; ok {
			fillHandicap(periods[period].Handicap, betOffer)
			continue
		}

		// Double chance
		if strings.HasPrefix(label, "Double Chance") {
			trimLabel := strings.TrimPrefix(label, "Double Chance")
			if period := footballPeriod(trimLabel); period >= 0 {
				fillDoubleChance(periods[period].Handicap, betOffer)
				continue
			}
			continue
		}

		// Draw No Bet
		if strings.HasPrefix(label, "Draw No Bet") {
			trimLabel := strings.TrimPrefix(label, "Draw No Bet")
			if period := footballPeriod(trimLabel); period >= 0 {
				fillDrawNoBet(periods[period].Handicap, betOffer)
				continue
			}
		}
	}

	resGame.Periods = periods

	resGame.SportName = shared.SOCCER
	resGame.LeagueName = normalizeFootballLeague(resGame.LeagueName)
	resGame.HomeName = normalizeFootballTeam(resGame.HomeName)
	resGame.AwayName = normalizeFootballTeam(resGame.AwayName)

	return resGame
}

func Tennis(resGame *shared.GameData, event *entity.EventOdds) *shared.GameData {
	periods := make([]shared.PeriodData, 0, 6)
	// periods[0] - общий результат матча
	// periods[1] - Set 1
	// periods[2] - Set 2
	// periods[3] - Set 3
	// periods[4] - Set 4
	// periods[5] - Set 5
	periods = matchHas(5, periods)

	for _, betOffer := range event.BetOffers {
		if betOffer.CashOutStatus != "ENABLED" {
			continue
		}

		label := betOffer.Criterion.EnglishLabel

		// 1X2 Match, Set1 ... Set5
		if period, ok := tennisMappings[label]; ok {
			periods[period].Win1x2 = fillWin1x2(betOffer)
			continue
		}

		// 1X2 label = "Set 2 - Game 6"
		if strings.HasPrefix(label, "Set ") && strings.Contains(label, " - Game ") && len(betOffer.Criterion.Order) == 2 {
			setNumber := betOffer.Criterion.Order[0]
			gameNumber := fmt.Sprintf("%d", betOffer.Criterion.Order[1])
			win1x2 := fillWin1x2(betOffer)
			periods[setNumber].Games[gameNumber] = &win1x2
			continue
		}

		// Totals
		if strings.HasPrefix(label, "Total Games") {
			trimLabel := strings.TrimPrefix(label, "Total Games")
			if setN := tennisSetN(trimLabel); setN >= 0 {
				fillTotals(periods[setN].Totals, betOffer)
				continue
			}
		}

		// Individual Totals
		if strings.HasPrefix(label, "Total games won by ") {
			trimLabel := strings.TrimPrefix(label, "Total games won by ")
			if period := tennisIndividualTotalSetN(trimLabel, resGame.HomeName); period >= 0 {
				fillTotals(periods[period].FirstTeamTotals, betOffer)
				continue
			}
			if period := tennisIndividualTotalSetN(trimLabel, resGame.AwayName); period >= 0 {
				fillTotals(periods[period].SecondTeamTotals, betOffer)
				continue
			}
		}

		// Handicap
		if strings.HasPrefix(label, "Game Handicap") {
			trimLabel := strings.TrimPrefix(label, "Game Handicap")
			if setN := tennisSetN(trimLabel); setN >= 0 {
				fillHandicap(periods[setN].Handicap, betOffer)
				continue
			}
		}
	}

	resGame.Periods = periods

	resGame.SportName = shared.TENNIS
	resGame.LeagueName = normalizeTennisLeague(resGame.LeagueName)
	resGame.HomeName = normalizeTennisTeam(resGame.HomeName)
	resGame.AwayName = normalizeTennisTeam(resGame.AwayName)

	return resGame
}

func Basketball(resGame *shared.GameData, event *entity.EventOdds) *shared.GameData {
	periods := make([]shared.PeriodData, 0, 7)
	// periods[0] - общий результат матча
	// periods[1] - первая четверть
	// periods[2] - вторая четверть
	// periods[3] - третья четверть
	// periods[4] - четвёртая четверть
	// periods[5] - первая половина матча
	// periods[6] - вторая половина матча
	periods = matchHas(7, periods)

	for _, betOffer := range event.BetOffers {
		label := betOffer.Criterion.EnglishLabel

		// 1X2
		if period, ok := basketballMappings[label]; ok {
			periods[period].Win1x2 = fillWin1x2(betOffer)
			continue
		}

		// Totals
		if period, ok := totalsMappings[label]; ok {
			fillTotals(periods[period].Totals, betOffer)
			continue
		}

		// Individual Totals
		if strings.HasPrefix(label, "Total Points by ") {
			trimLabel := strings.TrimPrefix(label, "Total Points by ")
			if period := basketballIndividualTotalPeriod(trimLabel, resGame.HomeName); period >= 0 {
				fillTotals(periods[period].FirstTeamTotals, betOffer)
				continue
			}
			if period := basketballIndividualTotalPeriod(trimLabel, resGame.AwayName); period >= 0 {
				fillTotals(periods[period].SecondTeamTotals, betOffer)
				continue
			}
		}

		// Handicap
		if period, ok := handicapBasketballMappings[label]; ok {
			fillHandicap(periods[period].Handicap, betOffer)
			continue
		}

		//// Draw No Bet
		if strings.HasPrefix(label, "Draw No Bet - ") {
			trimLabel := strings.TrimPrefix(label, "Draw No Bet - ")
			if period, ok := basketballMappings[trimLabel]; ok {
				fillDrawNoBet(periods[period].Handicap, betOffer)
				continue
			}
		}
	}

	resGame.Periods = periods

	resGame.SportName = shared.BASKETBALL
	resGame.LeagueName = normalizeBasketballLeague(resGame.LeagueName)
	resGame.HomeName = normalizeBasketballTeam(resGame.HomeName)
	resGame.AwayName = normalizeBasketballTeam(resGame.AwayName)

	return resGame
}
