package parse

import (
	"github.com/stretchr/testify/assert"
	"livebets/parse_betcenter/internal/entity"
	"livebets/parse_betcenter/internal/parse/suite"
	"strconv"
	"testing"
)

const (
	// Теннисный матч, в котором идет SET1
	tennisFile1Name       = "tennis_match1.json"
	tennisMatch1Id  int64 = 28935531

	// Теннисный матч, в котором идет SET2
	tennisFile2Name       = "tennis_match2.json"
	tennisMatch2Id  int64 = 28936331
)

func TestTennisMatch1Name(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	assert.Equal(t, "Brancaccio, Raul", resGame.HomeName, "HomeName")
	assert.Equal(t, "Novak, Dennis", resGame.AwayName, "AwayName")
	assert.Equal(t, "Tennis - Challenger Nottingham Singles", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 15., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, entity.SportTennis, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, entity.ParserName, resGame.Source, "Source")
}

func TestTennisMatch2Name(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	assert.Equal(t, "Gakhov, Ivan", resGame.HomeName, "HomeName")
	assert.Equal(t, "Rehberg, Max Hans", resGame.AwayName, "AwayName")
	assert.Equal(t, "Tennis - Challenger Oeiras Singles", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 30., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 15., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch2Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch2Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, entity.SportTennis, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, entity.ParserName, resGame.Source, "Source")
}

func TestTennisMatch1Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := entity.Win1x2Struct{
		Win1: 3.25,
		Win2: 1.33,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch2Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	expected := entity.Win1x2Struct{
		Win1: 6.,
		Win2: 1.12,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch1Time1Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := entity.Win1x2Struct{
		Win1: 4.,
		Win2: 1.22,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestTennisMatch2Time1Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	expected := entity.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestTennisMatch1Time2Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	expected := entity.Win1x2Struct{
		Win1: 2.38,
		Win2: 1.53,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

func TestTennisMatch2Time2Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]
	expected := entity.Win1x2Struct{
		Win1: 3.,
		Win2: 1.36,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

func TestTennisMatch2Time3Win1x2(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[3]
	expected := entity.Win1x2Struct{
		Win1: 2.,
		Win2: 1.73,
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

/*
func TestTennisMatch1Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*entity.WinLessMore{
		"17.5": {WinLess: 1.85, WinMore: 1.85},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch2Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*entity.WinLessMore{
		"27.5": {WinLess: 1.75, WinMore: 1.85},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch1FirstTeamTotals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.FirstTeamTotals), "There are no FirstTeamTotals")
	expected := map[string]*entity.WinLessMore{
		"5.5": {WinLess: 1.85, WinMore: 1.85},
	}
	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch2FirstTeamTotals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.FirstTeamTotals), "There are no FirstTeamTotals")
	expected := map[string]*entity.WinLessMore{
		"13.5": {WinLess: 1.8, WinMore: 1.8},
	}
	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch1SecondTeamTotals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.SecondTeamTotals), "There are no SecondTeamTotals")
	expected := map[string]*entity.WinLessMore{
		"12.5": {WinLess: 1.43, WinMore: 2.6},
	}
	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestTennisMatch2SecondTeamTotals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.SecondTeamTotals), "There are no SecondTeamTotals")
	expected := map[string]*entity.WinLessMore{
		"12.5": {WinLess: 1.85, WinMore: 1.75},
	}
	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}
func TestTennisMatch1Time1Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	assert.NotEqual(t, 0, len(period.Totals), "There are no SET1 totals")

	expected := map[string]*entity.WinLessMore{
		"6.5":  {WinLess: 5.4, WinMore: 1.11},
		"7.5":  {WinLess: 1.9, WinMore: 1.8},
		"8.5":  {WinLess: 1.48, WinMore: 2.45},
		"9.5":  {WinLess: 1.11, WinMore: 5.4},
		"10.5": {WinLess: 1.04, WinMore: 7.85},
		"12.5": {WinLess: 1.02, WinMore: 9.85},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestTennisMatch2Time1Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[1]

	assert.Equal(t, 0, len(period.Totals), "There are no SET1 totals")

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestTennisMatch1Time2Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	assert.Equal(t, 0, len(period.Totals), "There are no SET2 totals")

	expected := map[string]*entity.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestTennisMatch2Time2Totals(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[2]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET2 totals")

	expected := map[string]*entity.WinLessMore{
		"9.5":  {WinLess: 2.7, WinMore: 1.35},
		"10.5": {WinLess: 1.37, WinMore: 2.65},
		"12.5": {WinLess: 1.17, WinMore: 3.9},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestTennisMatch1Handicap(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*entity.WinHandicap{
		"6":  {Win1: 2.05, Win2: 0},
		"-7": {Win1: 0., Win2: 1.65},
	}
	for key, handicap := range period.Handicap {
		expected := expecteds[key]
		assert.Equal(t, expected.Win1, handicap.Win1, "Handicap.Win1 "+key)
		assert.Equal(t, expected.Win2, handicap.Win2, "Handicap.Win2 "+key)
	}
}

func TestTennisMatch2Handicap(t *testing.T) {

	match := suite.GetBetcenterMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := BetcenterToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*entity.WinHandicap{
		"2":  {Win1: 0, Win2: 2.05},
		"-3": {Win1: 1.6, Win2: 0},
	}
	for key, handicap := range period.Handicap {
		expected := expecteds[key]
		assert.Equal(t, expected.Win1, handicap.Win1, "Handicap.Win1 "+key)
		assert.Equal(t, expected.Win2, handicap.Win2, "Handicap.Win2 "+key)
	}
}
*/
