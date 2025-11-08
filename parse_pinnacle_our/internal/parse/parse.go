package parse

import (
	"fmt"
	"livebets/parse_pinnacle_our/internal/entity"
	"livebets/shared"
	"strings"
)

func Football(responseGame *entity.ResponseGame, odd *entity.EventOdd) {
	responseGame.SportName = shared.SOCCER
	responseGame.LeagueName = NormalizeFootballLeague(responseGame.LeagueName)
	responseGame.HomeName = NormalizeFootballTeam(responseGame.HomeName)
	responseGame.AwayName = NormalizeFootballTeam(responseGame.AwayName)

	if odd.Status != "open" && !odd.IsAlternate {
		return
	}

	if len(responseGame.Periods) == 0 {
		// periods[0] - общий результат матча
		// periods[1] - первый тайм
		// periods[2] - второй тайм
		responseGame.Periods = matchHas(2, responseGame.Periods)
	}

	periodNum := odd.Period
	if 0 > periodNum || periodNum > 2 {
		return
	}

	switch odd.Type {
	case "moneyline":
		win1x2 := shared.Win1x2Struct{}
		for _, price := range odd.Prices {
			switch price.Designation {
			case "home":
				win1x2.Win1 = priceToOdd(price.Price)
			case "draw":
				win1x2.WinNone = priceToOdd(price.Price)
			case "away":
				win1x2.Win2 = priceToOdd(price.Price)
			}
		}
		responseGame.Periods[periodNum].Win1x2 = win1x2

	case "total":
		fillTotals(responseGame.Periods[periodNum].Totals, odd)

	case "team_total":
		switch odd.Side {
		case "home":
			fillTotals(responseGame.Periods[periodNum].FirstTeamTotals, odd)
		case "away":
			fillTotals(responseGame.Periods[periodNum].SecondTeamTotals, odd)
		}

	case "spread":
		for _, price := range odd.Prices {
			switch price.Designation {
			case "home":
				line := floatToLine(price.Points)
				handicapLine := getHandicapLine(responseGame.Periods[periodNum].Handicap, line)
				handicapLine.Win1 = priceToOdd(price.Price)
			case "away":
				line := floatToLine(price.Points)
				handicapLine := getHandicapLine(responseGame.Periods[periodNum].Handicap, line)
				handicapLine.Win2 = priceToOdd(price.Price)
			}
		}

	default:
		fmt.Println("Unparsed:", odd.Type)
	}
	//
	//	// Check status
	//	if period.Status != 1 {
	//		continue
	//	}
	//
	//	if period.Number < 0 || period.Number > 2 {
	//		continue
	//	}
	//
	//	// Extract money line
	//	resPeriod.Win1x2.Win1 = shared.Odd{Value: period.MoneyLine.Home}
	//	resPeriod.Win1x2.WinNone = shared.Odd{Value: period.MoneyLine.Draw}
	//	resPeriod.Win1x2.Win2 = shared.Odd{Value: period.MoneyLine.Away}
	//
	//	// Extract spreads
	//	for _, spread := range period.Spreads {
	//
	//		homeLine := floatToLine((event.AwayScore - event.HomeScore) + spread.Hdp)
	//		awayLine := floatToLine((event.HomeScore - event.AwayScore) - spread.Hdp)
	//
	//		if _, ok := resPeriod.Handicap[homeLine]; !ok {
	//			resPeriod.Handicap[homeLine] = &shared.WinHandicap{}
	//		}
	//		resPeriod.Handicap[homeLine].Win1 = shared.Odd{Value: spread.Home}
	//
	//		if _, ok := resPeriod.Handicap[awayLine]; !ok {
	//			resPeriod.Handicap[awayLine] = &shared.WinHandicap{}
	//		}
	//		resPeriod.Handicap[awayLine].Win2 = shared.Odd{Value: spread.Away}
	//	}
	//
	//	// Extract totals
	//	for _, total := range period.Totals {
	//		detailBet := floatToLine(total.Points)
	//		resPeriod.Totals[detailBet] = &shared.WinLessMore{WinMore: shared.Odd{Value: total.Over}, WinLess: shared.Odd{Value: total.Under}}
	//	}
	//
	//	// Extract team total
	//	detailBetHome := floatToLine(period.TeamTotal.Home.Points)
	//	if detailBetHome != "0.0" {
	//		resPeriod.FirstTeamTotals[detailBetHome] = &shared.WinLessMore{
	//			WinMore: shared.Odd{Value: period.TeamTotal.Home.Over},
	//			WinLess: shared.Odd{Value: period.TeamTotal.Home.Under},
	//		}
	//	}
	//
	//	detailBetAway := floatToLine(period.TeamTotal.Away.Points)
	//	if detailBetAway != "0.0" {
	//		resPeriod.SecondTeamTotals[detailBetAway] = &shared.WinLessMore{
	//			WinMore: shared.Odd{Value: period.TeamTotal.Away.Over},
	//			WinLess: shared.Odd{Value: period.TeamTotal.Away.Under},
	//		}
	//	}
	//
	//	resPeriods[period.Number] = *resPeriod
	//}
	//
	//responseGame.Periods = resPeriods
}

func Tennis(tennisData map[int64]*entity.ResponseGame, leagues []entity.LeagueODDS) map[int64]*shared.GameData {
	results := make(map[int64]*shared.GameData, 0)

	for _, league := range leagues {
		for _, event := range league.Events {

			// If not exist match
			if _, ok := tennisData[event.ID]; !ok {
				continue
			}

			children, ok := tennisData[event.ID]
			if !ok {
				continue
			}

			parent, ok := tennisData[children.ParentId]
			if !ok {
				continue
			}

			if _, ok = results[children.ParentId]; !ok {
				results[children.ParentId] = &shared.GameData{
					Pid:        parent.Pid,
					LeagueName: normalizeTennisLeague(parent.LeagueName),
					HomeName:   normalizeTennisTeam(parent.HomeName),
					AwayName:   normalizeTennisTeam(parent.AwayName),
					MatchId:    parent.MatchId,
					HomeScore:  event.HomeScore,
					AwayScore:  event.AwayScore,
					SportName:  shared.TENNIS,
				}
			}
			gameData := results[children.ParentId]

			if gameData.Periods == nil {
				gameData.Periods = make([]shared.PeriodData, 6)
			}

			resPeriods := gameData.Periods

			for _, period := range event.Periods {
				var gameNumber string = ""

				if period.Number > 5 {
					gameNumber = fmt.Sprint((period.Number-6)%13 + 1)
					period.Number = (period.Number-6)/13 + 1
				}

				var resPeriod shared.PeriodData = resPeriods[period.Number]

				// Init maps if nil
				if resPeriod.Games == nil {
					resPeriod.Games = make(map[string]*shared.Win1x2Struct)
				}
				if resPeriod.Totals == nil {
					resPeriod.Totals = make(map[string]*shared.WinLessMore)
				}
				if resPeriod.Handicap == nil {
					resPeriod.Handicap = make(map[string]*shared.WinHandicap)
				}
				if resPeriod.FirstTeamTotals == nil {
					resPeriod.FirstTeamTotals = make(map[string]*shared.WinLessMore)
				}
				if resPeriod.SecondTeamTotals == nil {
					resPeriod.SecondTeamTotals = make(map[string]*shared.WinLessMore)
				}

				// Check status
				if period.Status != 1 {
					continue
				}

				// Extract money line
				if period.MoneyLine.Home != 0 {
					if gameNumber != "" {
						resPeriod.Games[gameNumber] = &shared.Win1x2Struct{
							Win1:    shared.Odd{Value: period.MoneyLine.Home},
							WinNone: shared.Odd{Value: period.MoneyLine.Draw},
							Win2:    shared.Odd{Value: period.MoneyLine.Away},
						}
					} else {
						resPeriod.Win1x2.Win1 = shared.Odd{Value: period.MoneyLine.Home}
						resPeriod.Win1x2.WinNone = shared.Odd{Value: period.MoneyLine.Draw}
						resPeriod.Win1x2.Win2 = shared.Odd{Value: period.MoneyLine.Away}
					}
				}

				// Extract totals
				for _, total := range period.Totals {
					if period.Number == 0 && total.Points < 5.0 {
						// total.Points - количество сетов
						// Total в сетах не учитываем
						// Handicap в сетах не учитываем
						goto loopEnd
					}
					detailBet := floatToLine(total.Points)
					resPeriod.Totals[detailBet] = &shared.WinLessMore{WinMore: shared.Odd{Value: total.Over}, WinLess: shared.Odd{Value: total.Under}}
				}

				// Extract team total
				if period.TeamTotal.Home.Points != 0 {
					detailBetHome := floatToLine(period.TeamTotal.Home.Points)
					resPeriod.FirstTeamTotals[detailBetHome] = &shared.WinLessMore{
						WinMore: shared.Odd{Value: period.TeamTotal.Home.Over},
						WinLess: shared.Odd{Value: period.TeamTotal.Home.Under},
					}
				}

				if period.TeamTotal.Away.Points != 0 {
					detailBetAway := floatToLine(period.TeamTotal.Away.Points)
					resPeriod.SecondTeamTotals[detailBetAway] = &shared.WinLessMore{
						WinMore: shared.Odd{Value: period.TeamTotal.Away.Over},
						WinLess: shared.Odd{Value: period.TeamTotal.Away.Under},
					}
				}

				// Extract spreads
				for _, spread := range period.Spreads {
					if !strings.Contains(children.HomeName, "Games") {
						break
					}

					homeLine := floatToLine((event.AwayScore - event.HomeScore) + spread.Hdp)
					awayLine := floatToLine((event.HomeScore - event.AwayScore) - spread.Hdp)

					if _, ok := resPeriod.Handicap[homeLine]; !ok {
						resPeriod.Handicap[homeLine] = &shared.WinHandicap{}
					}
					resPeriod.Handicap[homeLine].Win1 = shared.Odd{Value: spread.Home}

					if _, ok := resPeriod.Handicap[awayLine]; !ok {
						resPeriod.Handicap[awayLine] = &shared.WinHandicap{}
					}
					resPeriod.Handicap[awayLine].Win2 = shared.Odd{Value: spread.Away}
				}

			loopEnd:
				resPeriods[period.Number] = resPeriod
			}

			gameData.Periods = resPeriods
		}
	}

	return results
}

func Basketball(responseGame *entity.ResponseGame, odd *entity.EventOdd) {
	responseGame.SportName = shared.BASKETBALL
	responseGame.LeagueName = normalizeBasketballLeague(responseGame.LeagueName)
	responseGame.HomeName = normalizeBasketballTeam(responseGame.HomeName)
	responseGame.AwayName = normalizeBasketballTeam(responseGame.AwayName)

	//// Parse periods
	//resPeriods := make([]shared.PeriodData, 6)
	//for _, period := range event.Periods {
	//	resPeriod := newPeriod()
	//
	//	// Check status
	//	if period.Status != 1 {
	//		continue
	//	}
	//
	//	if period.Number < 0 || period.Number > 6 {
	//		continue
	//	}
	//
	//	// Extract money line
	//	resPeriod.Win1x2.Win1 = shared.Odd{Value: period.MoneyLine.Home}
	//	resPeriod.Win1x2.WinNone = shared.Odd{Value: period.MoneyLine.Draw}
	//	resPeriod.Win1x2.Win2 = shared.Odd{Value: period.MoneyLine.Away}
	//
	//	// Extract spreads
	//	for _, spread := range period.Spreads {
	//
	//		homeLine := floatToLine((event.AwayScore - event.HomeScore) + spread.Hdp)
	//		awayLine := floatToLine((event.HomeScore - event.AwayScore) - spread.Hdp)
	//
	//		if _, ok := resPeriod.Handicap[homeLine]; !ok {
	//			resPeriod.Handicap[homeLine] = &shared.WinHandicap{}
	//		}
	//		resPeriod.Handicap[homeLine].Win1 = shared.Odd{Value: spread.Home}
	//
	//		if _, ok := resPeriod.Handicap[awayLine]; !ok {
	//			resPeriod.Handicap[awayLine] = &shared.WinHandicap{}
	//		}
	//		resPeriod.Handicap[awayLine].Win2 = shared.Odd{Value: spread.Away}
	//	}
	//
	//	// Extract totals
	//	for _, total := range period.Totals {
	//		detailBet := floatToLine(total.Points)
	//		resPeriod.Totals[detailBet] = &shared.WinLessMore{WinMore: shared.Odd{Value: total.Over}, WinLess: shared.Odd{Value: total.Under}}
	//	}
	//
	//	// Extract team total
	//	detailBetHome := floatToLine(period.TeamTotal.Home.Points)
	//	if detailBetHome != "0.0" {
	//		resPeriod.FirstTeamTotals[detailBetHome] = &shared.WinLessMore{
	//			WinMore: shared.Odd{Value: period.TeamTotal.Home.Over},
	//			WinLess: shared.Odd{Value: period.TeamTotal.Home.Under},
	//		}
	//	}
	//
	//	detailBetAway := floatToLine(period.TeamTotal.Away.Points)
	//	if detailBetAway != "0.0" {
	//		resPeriod.SecondTeamTotals[detailBetAway] = &shared.WinLessMore{
	//			WinMore: shared.Odd{Value: period.TeamTotal.Away.Over},
	//			WinLess: shared.Odd{Value: period.TeamTotal.Away.Under},
	//		}
	//	}
	//
	//	// period.Number:
	//	// 0 - match
	//	// 1 - 1st Half
	//	// 3 - 1st Quarter
	//	// 4 - 2nd Quarter
	//	// 5 - 3rd Quarter
	//	// 6 - 4th Quarter
	//	var resPeriodNumber int64
	//	switch period.Number {
	//	case 0: // Match
	//		resPeriodNumber = 0
	//	case 1: // 1st Half (1)
	//		// 1st Half (1) => 5
	//		resPeriodNumber = 5
	//	case 3, 4, 5, 6: // 1st Quarter (3) ... 4th Quarter (6)
	//		// 1st Quarter (3) => 1
	//		resPeriodNumber = period.Number - 2
	//	default:
	//		continue
	//	}
	//	resPeriods[resPeriodNumber] = *resPeriod
	//}
	//
	//responseGame.Periods = resPeriods
}
