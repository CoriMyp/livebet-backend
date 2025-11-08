package parse

import (
	"encoding/json"
	"fmt"
	"livebets/parse_sbbet/internal/api/web_odds"
	"livebets/parse_sbbet/internal/entity"
	"livebets/shared"
	"strconv"
	"strings"
	"time"
)

func SbBetSocketEventToResponseGame(event *entity.Event) *shared.GameData {
	resGame := &shared.GameData{
		Pid:        event.Id,
		LeagueName: event.LeagueName,
		MatchId:    strconv.FormatInt(int64(event.Id), 10),
	}

	teams := strings.Split(event.EventName, " - ")
	if len(teams) == 2 {
		resGame.HomeName = teams[0]
		resGame.AwayName = teams[1]
	}

	//if len(event.Score) == 2 {
	//	resGame.HomeScore = match.Scores[0]
	//	resGame.AwayScore = match.Scores[1]
	//}

	switch entity.SportId(event.SportId) {
	case entity.FootballId: // Football
		resGame.SportName = shared.SOCCER // Football
		resGame.Periods = parseFootballSocketEvent(event)

		resGame.LeagueName = normalizeFootballLeague(resGame.LeagueName)
		resGame.HomeName = normalizeFootballTeam(resGame.HomeName)
		resGame.AwayName = normalizeFootballTeam(resGame.AwayName)

	case entity.TennisId: // Tennis
		resGame.SportName = shared.TENNIS
		resGame.Periods = parseTennisSocketEvent(event)

		resGame.LeagueName = normalizeTennisLeague(resGame.LeagueName)
		resGame.HomeName = normalizeTennisTeam(resGame.HomeName)
		resGame.AwayName = normalizeTennisTeam(resGame.AwayName)
	}

	// Add config data
	resGame.CreatedAt = time.Now()
	resGame.Source = shared.SBBET

	return resGame
}

func SbBetWebEventToResponseGame(event *web_odds.Event) *shared.GameData {
	resGame := &shared.GameData{
		LeagueName: event.LeagueName,
	}

	if event.Id == 0 { // PreMatch
		pId, _ := strconv.ParseInt(event.Code, 10, 64)
		resGame.Pid = pId
		resGame.MatchId = event.Code
	} else {
		resGame.Pid = int64(event.Id)
		resGame.MatchId = strconv.FormatInt(int64(event.Id), 10)
	}

	teams := strings.Split(event.EventName, " - ")
	if len(teams) == 2 {
		resGame.HomeName = teams[0]
		resGame.AwayName = teams[1]
	}

	score := ""

	switch entity.SportId(event.SportId) {
	case entity.FootballId: // Football
		resGame.SportName = shared.SOCCER // Football
		resGame.Periods = parseFootballWebEvent(event)

		resGame.LeagueName = normalizeFootballLeague(resGame.LeagueName)
		resGame.HomeName = normalizeFootballTeam(resGame.HomeName)
		resGame.AwayName = normalizeFootballTeam(resGame.AwayName)

		// Score
		var result entity.LongResults
		if err := json.Unmarshal([]byte(event.Result.ResultJson), &result); err != nil {
			//return nil
		}
		score = result.FH.G

	case entity.TennisId: // Tennis
		resGame.SportName = shared.TENNIS
		resGame.Periods = parseTennisWebEvent(event)

		resGame.LeagueName = normalizeTennisLeague(resGame.LeagueName)
		resGame.HomeName = normalizeTennisTeam(resGame.HomeName)
		resGame.AwayName = normalizeTennisTeam(resGame.AwayName)

		if event.Result.Goals != nil {
			score = event.Result.Goals.Sets
		}
	}

	scores := strings.Split(score, "-")
	if len(scores) == 2 {
		resGame.HomeScore, _ = strconv.ParseFloat(scores[0], 64)
		resGame.AwayScore, _ = strconv.ParseFloat(scores[1], 64)
	}

	// Add config data
	resGame.CreatedAt = time.Now()
	resGame.Source = shared.SBBET

	return resGame
}

func parseFootballSocketEvent(event *entity.Event) []shared.PeriodData {

	periods := make([]shared.PeriodData, 0, 3)
	// periods[0] - общий результат матча
	// periods[1] - первый период матча
	// periods[2] - второй период матча
	periods = matchHas(1, periods)

	for _, odd := range event.Odds {
		if odd.Value == 1. {
			continue
		}
		parseFootballOdd(&periods, odd.BetId, odd.Value, odd.Result)
	}

	return periods
}

func parseFootballWebEvent(event *web_odds.Event) []shared.PeriodData {

	periods := make([]shared.PeriodData, 0, 3)
	// periods[0] - общий результат матча
	// periods[1] - первый период матча
	periods = matchHas(1, periods)

	for _, odd := range event.Odds {
		if odd.Value == 100 {
			continue
		}

		if odd.U > 0 {
			continue
		}

		value := float64(odd.Value) / 100

		parseFootballOdd(&periods, odd.BetId, value, odd.Result)
	}

	return periods
}

func parseFootballOdd(periods *[]shared.PeriodData, betId int32, value float64, result string) {
	switch betId {

	// Win1x2
	case 1, 2, 3: // Match
		fillFootballWin1x2(&(*periods)[0].Win1x2, betId, value)
	case 7, 8, 9: // First half
		fillFootballWin1x2(&(*periods)[1].Win1x2, betId, value)

	// Double chance
	case 4, 5, 6: // Match
		fillFootballDoubleChance((*periods)[0].Handicap, betId, value)

	// Totals
	case 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46: // Match
		fillFootballTotals((*periods)[0].Totals, betId, value)

	case 66, 67, 68, 69, 70, 72, 73, 74: // First half 66..73 (66,70 = "0.5")
		fillFootballTotals((*periods)[1].Totals, betId, value)

	case 109, 110, 111:
		fillFootballTeamTotals((*periods)[0].FirstTeamTotals, betId, value)

	case 144, 145, 146:
		fillFootballTeamTotals((*periods)[0].SecondTeamTotals, betId, value)

	// Rest of the match
	case 429, 430, 431: // Rest of the match 429, 430, 431
		fillFootballRestOfTheMatch((*periods)[0].Handicap, betId, value, result)

	case 435, 436, 437: // Rest of the first half 435, 436, 437
		fillFootballRestOfTheMatch((*periods)[1].Handicap, betId, value, result)
	}
}

func parseTennisSocketEvent(event *entity.Event) []shared.PeriodData {
	periods := make([]shared.PeriodData, 0, 2)
	// periods[0] - общий результат матча
	// periods[1] - первый set матча
	periods = matchHas(1, periods)

	for _, odd := range event.Odds {
		if odd.Value == 1. {
			continue
		}
		parseTennisOdd(&periods, odd.BetId, odd.Value, odd.Line)
	}

	return periods
}

func parseTennisWebEvent(event *web_odds.Event) []shared.PeriodData {
	periods := make([]shared.PeriodData, 0, 2)
	// periods[0] - общий результат матча
	// periods[1] - первый set матча
	periods = matchHas(1, periods)

	for _, odd := range event.Odds {
		if odd.Value == 100 {
			// value == 1.
			continue
		}

		if odd.U > 0 {
			continue
		}

		value := float64(odd.Value) / 100

		floatLine := float64(odd.Line) / 100
		line := fmt.Sprintf("%.1f", floatLine)

		parseTennisOdd(&periods, odd.BetId, value, line)
	}

	return periods
}

func parseTennisOdd(periods *[]shared.PeriodData, betId int32, value float64, line string) {
	switch betId {
	case 881, 882:
		fillTennisWin1x2(&(*periods)[0].Win1x2, betId, value)
	case 883, 884:
		fillTennisWin1x2(&(*periods)[1].Win1x2, betId, value)
	case 885, 886:
		*periods = matchHas(2, *periods)
		fillTennisWin1x2(&(*periods)[2].Win1x2, betId, value)

	// Handicap
	case 887, 888: // Handicap in sets (not used)
	case 889, 890:

	case 893, 894:
		fillHandicap((*periods)[0].Handicap, betId, value, line)

	//Totals
	case 895, 896:
		fillTotalsMap((*periods)[0].Totals, betId, value, line)
	case 897, 898:
		fillTotalsMap((*periods)[1].Totals, betId, value, line)
	case 899, 900:
		*periods = matchHas(2, *periods)
		fillTotalsMap((*periods)[2].Totals, betId, value, line)
	case 901, 902:
		*periods = matchHas(3, *periods)
		fillTotalsMap((*periods)[3].Totals, betId, value, line)
	case 903, 904:
		*periods = matchHas(4, *periods)
		fillTotalsMap((*periods)[4].Totals, betId, value, line)

	// Teams totals
	case 911, 912:
		fillTotalsMap((*periods)[0].FirstTeamTotals, betId, value, line)
	case 913, 914:
		fillTotalsMap((*periods)[0].SecondTeamTotals, betId, value, line)
	}
}
