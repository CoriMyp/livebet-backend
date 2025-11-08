package parse

import (
	"github.com/stretchr/testify/assert"
	"livebets/parse_betcenter/internal/entity"
	"livebets/parse_betcenter/internal/parse/suite"
	"strconv"
	"testing"
)

const (
	// Футбольный матч1
	footballFile1Name       = "football_match1.json"
	footballMatch1Id  int64 = 28922451
	// Футбольный матч2
	footballFile2Name       = "football_match2.json"
	footballMatch2Id  int64 = 28922391
	// Футбольный матч3
	footballFile3Name       = "football_match3.json"
	footballMatch3Id  int64 = 28922391
)

func TestFootballMatch1Name(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	assert.Equal(t, "Khor Fakkan Club", resGame.HomeName, "HomeName")
	assert.Equal(t, "Baniyas SC", resGame.AwayName, "AwayName")
	assert.Equal(t, "United Arab Emirates Arabian Gulf League", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 1., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, entity.SportSoccer, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, entity.ParserName, resGame.Source, "Source")
}

func TestFootballMatch2Name(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	assert.Equal(t, "Ethiopian Medhin", resGame.HomeName, "HomeName")
	assert.Equal(t, "Shire Endaselassie FC", resGame.AwayName, "AwayName")
	assert.Equal(t, "Ethiopia Premier League", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 1., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch2Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch2Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, entity.SportSoccer, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, entity.ParserName, resGame.Source, "Source")
}

/*func TestFootballMatch3Name(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	assert.Equal(t, "Cardiff U21", resGame.HomeName, "HomeName")
	assert.Equal(t, "Watford U21", resGame.AwayName, "AwayName")
	assert.Equal(t, "ENGLAND, Premier League Cup", resGame.LeagueName, "LeagueName")

	assert.Equal(t, footballMatch3Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch3Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, entity.SportSoccer, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, entity.ParserName, resGame.Source, "Source")
}
*/

func TestFootballMatch1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	expected := entity.Win1x2Struct{
		Win1:    1.67,
		WinNone: 3.4,
		Win2:    4.33,
	}

	period := resGame.Periods[0]

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	expected := entity.Win1x2Struct{
		Win1:    1.1,
		WinNone: 5.92,
		Win2:    41.93,
	}

	period := resGame.Periods[0]

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

/*
func TestFootballMatch3Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := entity.Win1x2Struct{
		Win1:    0,
		WinNone: 0,
		Win2:    0,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}
*/

func TestFootballMatch1Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := entity.Win1x2Struct{
		Win1:    1.29,
		WinNone: 3.75,
		Win2:    13,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch2Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := entity.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

/*
func TestFootballMatch3Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := entity.Win1x2Struct{
		Win1:    0,
		WinNone: 0,
		Win2:    0,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}
*/

func TestFootballMatch1Time2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := entity.Win1x2Struct{
		Win1:    3.5,
		WinNone: 2.38,
		Win2:    2.38,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

func TestFootballMatch2Time2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := entity.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

/*
func TestFootballMatch3Time2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := entity.Win1x2Struct{
		Win1:    0,
		WinNone: 0,
		Win2:    0,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}
*/

func TestFootballMatch1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{
		"2.5": {WinLess: 2.5, WinMore: 1.5},
		"3.5": {WinLess: 1.44, WinMore: 2.62},
		"4.5": {WinLess: 1.17, WinMore: 5},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{
		"1.5": {WinLess: 2.11, WinMore: 1.59},
		"2.5": {WinLess: 1.22, WinMore: 3.74},
		"3.5": {WinLess: 1.03, WinMore: 8.44},
		"4.5": {WinLess: 1, WinMore: 10.92},
		"5.5": {WinLess: 1, WinMore: 30.56},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

/*
func TestFootballMatch3Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{
		"4.5": {WinLess: 1.12, WinMore: 4.85},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}
*/

func TestFootballMatch1Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{
		"1.5": {WinLess: 1.8, WinMore: 1.91},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch2Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch1Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch2Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch2FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{
		"1.5": {WinLess: 1.7, WinMore: 1.98},
		"2.5": {WinLess: 1.1, WinMore: 6.06},
		"3.5": {WinLess: 1.01, WinMore: 10.4},
		"4.5": {WinLess: 1., WinMore: 11.09},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch2SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinLessMore{
		"0.5": {WinLess: 1.22, WinMore: 3.6},
		"1.5": {WinLess: 1.01, WinMore: 10.2},
		"2.5": {WinLess: 1., WinMore: 30.55},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch1Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch2Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch1Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch2Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

/*
func TestFootballMatch1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinHandicap{
		"-1.5": {Win1: 2.75, Win2: 0},
		"0.5":  {Win1: 0., Win2: 3.45},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinHandicap{
		"0.5":  {Win1: 1.87, Win2: 0},
		"-1.5": {Win1: 0, Win2: 4.25},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch3Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*entity.WinHandicap{
		"1.5":  {Win1: 0, Win2: 11},
		"-2.5": {Win1: 11, Win2: 0},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch1Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinHandicap{
		"-1.5": {Win1: 8, Win2: 0},
		"0.5":  {Win1: 0., Win2: 9.2},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Time1Handicap")
}

func TestFootballMatch2Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinHandicap{
		"-1.5": {Win1: 0, Win2: 6.9},
		"0.5":  {Win1: 5.1, Win2: 0},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Time1Handicap")
}

func TestFootballMatch3Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*entity.WinHandicap{}

	suite.CheckHandicap(t, expected, period.Handicap, "Time1Handicap")
}

func TestFootballMatch1Time2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile1Name, footballMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*entity.WinHandicap{}

	suite.CheckHandicap(t, expected, period.Handicap, "Time2Handicap")
}

func TestFootballMatch2Time2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile2Name, footballMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*entity.WinHandicap{}

	suite.CheckHandicap(t, expected, period.Handicap, "Time2Handicap")
}

func TestFootballMatch3Time2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetBetcenterMatch(t, footballFile3Name, footballMatch3Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*entity.WinHandicap{}

	suite.CheckHandicap(t, expected, period.Handicap, "Time2Handicap")
}

*/
