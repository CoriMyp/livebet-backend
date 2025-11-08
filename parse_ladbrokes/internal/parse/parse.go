package parse

import (
	"fmt"
	"livebets/parse_ladbrokes/internal/entity"
	"livebets/shared"
	"strconv"
	"time"
)

func LadbrokesToResponseGame(event entity.Event) *shared.GameData {
	resGame := &shared.GameData{
		Pid:        event.EventInfo.ID,
		LeagueName: event.EventInfo.LeagueCountry + " - " + event.EventInfo.LeagueName,
		HomeName:   event.EventInfo.HomeTeam.Name,
		AwayName:   event.EventInfo.AwayTeam.Name,
		MatchId:    fmt.Sprintf("%d", event.EventInfo.ID),
	}

	homeScore, _ := strconv.ParseFloat(event.EventInfo.HomeTeam.Score, 64)
	awayScore, _ := strconv.ParseFloat(event.EventInfo.AwayTeam.Score, 64)
	resGame.HomeScore = homeScore
	resGame.AwayScore = awayScore

	switch event.EventInfo.SportId {
	case 1: // Football
		resGame.SportName = shared.SOCCER // Football
		resGame.Periods = parseFootball(event.BetGroupList)
		// Normalize
		resGame.LeagueName = normalizeFootballLeague(resGame.LeagueName)
		resGame.HomeName = normalizeFootballTeam(resGame.HomeName)
		resGame.AwayName = normalizeFootballTeam(resGame.AwayName)

	case 3: // Tennis
		resGame.SportName = shared.TENNIS
		resGame.Periods = parseTennis(event.BetGroupList)
		// Normalize
		resGame.LeagueName = event.EventInfo.LeagueName
		resGame.LeagueName = normalizeTennisLeague(resGame.LeagueName)
		resGame.HomeName = normalizeTennisTeam(resGame.HomeName)
		resGame.AwayName = normalizeTennisTeam(resGame.AwayName)
	}

	// Add config data
	resGame.CreatedAt = time.Now()
	resGame.Source = shared.LADBROKES

	return resGame
}

func parseFootball(betGroupList []entity.BetGroup) []shared.PeriodData {

	periods := make([]shared.PeriodData, 0, 3)
	// periods[0] - общий результат матча
	// periods[1] - первый период матча
	// periods[2] - второй период матча
	periods = matchHas(2, periods)

	for _, betGroup := range betGroupList {

		switch betGroup.BetName {

		// Win1x2

		case "MATCH RESULT": // 1X2
			fillWin1x2(&periods[0].Win1x2, betGroup.OddGroupList)

		case "1ST HALF - 1X2":
			fillWin1x2(&periods[1].Win1x2, betGroup.OddGroupList)

		case "2ND HALF - 1X2":
			fillWin1x2(&periods[2].Win1x2, betGroup.OddGroupList)

		// Totals

		case "O/U GOALS": // Totals
			fillTotals(periods[0].Totals, betGroup.OddGroupList)

		case "O/U GOALS (HALVES)": // Periods totals
			fillFootballHalvesTotals(&periods, betGroup.OddGroupList)

		case "O/U GOALS TEAM": // Teams totals
			fillFootballTeamTotals(&periods, betGroup.OddGroupList)

		case "O/U GOALS TEAM (HALVES)": // Team period totals
			fillFootballHalvesTeamTotals(&periods, betGroup.OddGroupList)

		// Handicap

		case "HANDICAP":
			fillFootballHandicap(periods[0].Handicap, betGroup.OddGroupList)

		case "1ST HALF - HANDICAP":
			fillFootballHandicap(periods[1].Handicap, betGroup.OddGroupList)

		case "2ND HALF - HANDICAP":
			fillFootballHandicap(periods[2].Handicap, betGroup.OddGroupList)

		case "DOUBLE CHANCE":
			fillFootballDoubleChance(periods[0].Handicap, betGroup.OddGroupList)

		case "DOUBLE CHANCE 1X (HALVES)", "DOUBLE CHANCE X2 (HALVES)":
			fillFootballDoubleChanceHalves(&periods, betGroup.OddGroupList)

		case "DRAW NO BET":
			fillFootballDrawNoBet(periods[0].Handicap, betGroup.OddGroupList)

		case "DRAW NO BET - HALVES":
			fillFootballDrawNoBetHalves(&periods, betGroup.OddGroupList)

		case "REST OF THE MATCH":
			fillFootballRestOfTheMatch(periods[0].Handicap, betGroup.OddGroupList)

		case "1X2 - REST OF THE HALF X":
			fillFootballRestOfTheHalf(&periods, betGroup.OddGroupList)

		}
	}

	return periods
}

func parseTennis(betGroupList []entity.BetGroup) []shared.PeriodData {

	periods := make([]shared.PeriodData, 0, 4)
	// periods[0] - общий результат матча
	// periods[1] - первый set матча
	// periods[2] - второй set матча
	periods = matchHas(2, periods)

	for _, betGroup := range betGroupList {

		switch betGroup.BetName {

		// Win1x2

		case "WINNER (RETIREMENT EXCLUDED)": // 1X2
			fillWin1x2(&periods[0].Win1x2, betGroup.OddGroupList)

		case "SET WINNER (RETIREMENT EXCLUDED)": // Set 1X2
			fillTennisWin1x2(&periods, betGroup.OddGroupList)

		case "GAME BETTING": // SetN GameM - 1X2
			fillTennisGameWin1x2(&periods, betGroup.OddGroupList)

		// Totals

		case "O/U GAMES": // Totals
			fillTotals(periods[0].Totals, betGroup.OddGroupList)

		case "SET X - O/U GAMES": // Set totals
			fillTennisSetTotals(&periods, betGroup.OddGroupList)

		case "PLAYER X - O/U GAMES": // Teams totals
			fillTennisTeamTotals(&periods, betGroup.OddGroupList)

		// Handicap

		case "HANDICAP GAMES": // Handicap in games
			fillTennisHandicap(periods[0].Handicap, betGroup.OddGroupList)

		//case "HANDICAP SET": // Handicap in sets - need to change format in entity\response.go
		//	fillTennisHandicap(periods[0].Handicap, betGroup.OddGroupList)

		case "SET 1 - HANDICAP GAMES": // Tennis
			fillTennisHandicap(periods[1].Handicap, betGroup.OddGroupList)

		}
	}

	return periods
}
