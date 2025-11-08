package parse

import (
	"github.com/stretchr/testify/assert"
	"livebets/parse_ladbrokes/internal/parse/suite"
	"livebets/shared"
	"strconv"
	"testing"
)

const (
	// Футбольный матч1
	footballFile1Name       = "football_match1.json"
	footballMatch1Id  int64 = 340
	// Футбольный матч2
	footballFile2Name       = "football_match2.json"
	footballMatch2Id  int64 = 6900
	// Футбольный матч3
	footballFile3Name       = "football_match3.json"
	footballMatch3Id  int64 = 326
	// Футбольный матч4 v.3.0
	footballFile4Name       = "football_match4.json"
	footballMatch4Id  int64 = 31030
	// Футбольный матч5 v.3.0
	footballFile5Name       = "football_match5.json"
	footballMatch5Id  int64 = 39003
	// Футбольный матч6 v.3.0
	footballFile6Name       = "football_match6.json"
	footballMatch6Id  int64 = 16633
	// Футбольный матч7 v.3.0 + "1ST HALF - HANDICAP"
	footballFile7Name       = "football_match7.json"
	footballMatch7Id  int64 = 6549
	// Футбольный матч8 prematch v.3.0
	footballFile8Name       = "football_match8.json"
	footballMatch8Id  int64 = 8170
)

func TestFootballMatch1Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "chelsea", resGame.HomeName, "HomeName")
	assert.Equal(t, "afc bournemouth", resGame.AwayName, "AwayName")
	assert.Equal(t, "england premier league", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 1., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch2Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "leamington", resGame.HomeName, "HomeName")
	assert.Equal(t, "chester", resGame.AwayName, "AwayName")
	assert.Equal(t, "england national league n/s", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 2., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch2Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch2Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch3Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile3Name, footballMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "west ham united", resGame.HomeName, "HomeName")
	assert.Equal(t, "fulham", resGame.AwayName, "AwayName")
	assert.Equal(t, "england premier league", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 2., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 1., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch3Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch3Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch4Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "peterborough united", resGame.HomeName, "HomeName")
	assert.Equal(t, "swansea city", resGame.AwayName, "AwayName")
	assert.Equal(t, "england professional development league", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch4Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch4Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch5Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "emirates club rak", resGame.HomeName, "HomeName")
	assert.Equal(t, "al dhafra", resGame.AwayName, "AwayName")
	assert.Equal(t, "united arab emirates arabian gulf reserve league", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch5Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch5Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch6Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "water", resGame.HomeName, "HomeName")
	assert.Equal(t, "maroons", resGame.AwayName, "AwayName")
	assert.Equal(t, "uganda cup", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 2., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch6Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch6Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch7Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "punjab", resGame.HomeName, "HomeName")
	assert.Equal(t, "jamshedpur", resGame.AwayName, "AwayName")
	assert.Equal(t, "india indian super league", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch7Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch7Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch8Name(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "cska moscow", resGame.HomeName, "HomeName")
	assert.Equal(t, "rostov", resGame.AwayName, "AwayName")
	assert.Equal(t, "international club friendly games", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, footballMatch8Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch8Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestFootballMatch1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.22},
		WinNone: shared.Odd{Value: 6.5},
		Win2:    shared.Odd{Value: 13},
	}

	period := resGame.Periods[0]

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 19},
		WinNone: shared.Odd{Value: 8.5},
		Win2:    shared.Odd{Value: 1.11},
	}

	period := resGame.Periods[0]

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch3Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 19},
		WinNone: shared.Odd{Value: 8.5},
		Win2:    shared.Odd{Value: 1.11},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch4Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 3.2},
		WinNone: shared.Odd{Value: 4.},
		Win2:    shared.Odd{Value: 1.83},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch5Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.85},
		WinNone: shared.Odd{Value: 3.1},
		Win2:    shared.Odd{Value: 3.4},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch6Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch7Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.75},
		WinNone: shared.Odd{Value: 3.},
		Win2:    shared.Odd{Value: 4.},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch8Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.1},
		WinNone: shared.Odd{Value: 3.45},
		Win2:    shared.Odd{Value: 2.95},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch4Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 3.25},
		WinNone: shared.Odd{Value: 2.75},
		Win2:    shared.Odd{Value: 2.3},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch5Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.8},
		WinNone: shared.Odd{Value: 1.8},
		Win2:    shared.Odd{Value: 4.3},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch8Time1Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.6},
		WinNone: shared.Odd{Value: 2.15},
		Win2:    shared.Odd{Value: 3.35},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch5Time2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.15},
		WinNone: shared.Odd{Value: 2.5},
		Win2:    shared.Odd{Value: 3.55},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time2Win1x2.Win2")
}

func TestFootballMatch8Time2Win1x2(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.35},
		WinNone: shared.Odd{Value: 2.45},
		Win2:    shared.Odd{Value: 3.1},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"1.5": {WinLess: shared.Odd{Value: 11.}, WinMore: shared.Odd{Value: 1.02}},
		"2.5": {WinLess: shared.Odd{Value: 3.32}, WinMore: shared.Odd{Value: 1.3}},
		"3.5": {WinLess: shared.Odd{Value: 1.8}, WinMore: shared.Odd{Value: 1.94}},
		"4.5": {WinLess: shared.Odd{Value: 1.29}, WinMore: shared.Odd{Value: 3.39}},
		"5.5": {WinLess: shared.Odd{Value: 1.09}, WinMore: shared.Odd{Value: 6.6}},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"3.5": {WinLess: shared.Odd{Value: 2.3}, WinMore: shared.Odd{Value: 1.4}},
		"4.5": {WinLess: shared.Odd{Value: 1.43}, WinMore: shared.Odd{Value: 2.22}},
		"5.5": {WinLess: shared.Odd{Value: 1.12}, WinMore: shared.Odd{Value: 3.9}},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch3Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile3Name, footballMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"3.5": {WinLess: shared.Odd{Value: 2.8}, WinMore: shared.Odd{Value: 1.4}},
		"4.5": {WinLess: shared.Odd{Value: 1.35}, WinMore: shared.Odd{Value: 3.04}},
		"5.5": {WinLess: shared.Odd{Value: 1.06}, WinMore: shared.Odd{Value: 7.9}},
		"6.5": {WinLess: shared.Odd{Value: 1}, WinMore: shared.Odd{Value: 18}},
		"7.5": {WinLess: shared.Odd{Value: 1}, WinMore: shared.Odd{Value: 31}},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch7Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 6.75}, WinMore: shared.Odd{Value: 1.03}},
		"1.5": {WinLess: shared.Odd{Value: 2.65}, WinMore: shared.Odd{Value: 1.35}},
		"2.5": {WinLess: shared.Odd{Value: 1.55}, WinMore: shared.Odd{Value: 2.15}},
		"3.5": {WinLess: shared.Odd{Value: 1.16}, WinMore: shared.Odd{Value: 3.85}},
		"4.5": {WinLess: shared.Odd{Value: 1.01}, WinMore: shared.Odd{Value: 7.75}},
		"5.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 15}},
		"6.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 23}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch8Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 12.}, WinMore: shared.Odd{Value: 1.}},
		"1.5": {WinLess: shared.Odd{Value: 3.95}, WinMore: shared.Odd{Value: 1.12}},
		"2.5": {WinLess: shared.Odd{Value: 1.99}, WinMore: shared.Odd{Value: 1.57}},
		"3.5": {WinLess: shared.Odd{Value: 1.35}, WinMore: shared.Odd{Value: 2.45}},
		"4.5": {WinLess: shared.Odd{Value: 1.08}, WinMore: shared.Odd{Value: 4.5}},
		"5.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 8.8}},
		"6.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 17.5}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch1Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch2Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch3Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile3Name, footballMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch4Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"1.5": {WinLess: shared.Odd{Value: 1.7}, WinMore: shared.Odd{Value: 1.81}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch5Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.47}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 9.5}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 19.}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch6Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch7Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.05}, WinMore: shared.Odd{Value: 1.52}},
		"1.5": {WinLess: shared.Odd{Value: 1.15}, WinMore: shared.Odd{Value: 3.55}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 9.5}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 20.}},
		"4.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 25.}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch8Time1Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 3.05}, WinMore: shared.Odd{Value: 1.22}},
		"1.5": {WinLess: shared.Odd{Value: 1.4}, WinMore: shared.Odd{Value: 2.3}},
		"2.5": {WinLess: shared.Odd{Value: 1.03}, WinMore: shared.Odd{Value: 5.6}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 14.5}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch1Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch2Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch3Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile3Name, footballMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch4Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch5Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 3.85}, WinMore: shared.Odd{Value: 1.13}},
		"1.5": {WinLess: shared.Odd{Value: 1.67}, WinMore: shared.Odd{Value: 1.8}},
		"2.5": {WinLess: shared.Odd{Value: 1.14}, WinMore: shared.Odd{Value: 3.7}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 8.}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch6Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}

func TestFootballMatch7Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 3.4}, WinMore: shared.Odd{Value: 1.17}},
		"1.5": {WinLess: shared.Odd{Value: 1.52}, WinMore: shared.Odd{Value: 2.}},
		"2.5": {WinLess: shared.Odd{Value: 1.09}, WinMore: shared.Odd{Value: 4.2}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch8Time2Totals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 4.2}, WinMore: shared.Odd{Value: 1.10}},
		"1.5": {WinLess: shared.Odd{Value: 1.72}, WinMore: shared.Odd{Value: 1.77}},
		"2.5": {WinLess: shared.Odd{Value: 1.15}, WinMore: shared.Odd{Value: 3.55}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 8.4}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

func TestFootballMatch1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch2FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch4FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"1.5": {WinLess: shared.Odd{Value: 1.68}, WinMore: shared.Odd{Value: 1.77}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch5FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"1.5": {WinLess: shared.Odd{Value: 1.54}, WinMore: shared.Odd{Value: 1.96}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch6FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.2}, WinMore: shared.Odd{Value: 3.25}},
		"1.5": {WinLess: shared.Odd{Value: 1.01}, WinMore: shared.Odd{Value: 7}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch7FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 3.45}, WinMore: shared.Odd{Value: 1.16}},
		"1.5": {WinLess: shared.Odd{Value: 1.55}, WinMore: shared.Odd{Value: 2.}},
		"2.5": {WinLess: shared.Odd{Value: 1.1}, WinMore: shared.Odd{Value: 4.2}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 9.5}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch8FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 4.3}, WinMore: shared.Odd{Value: 1.09}},
		"1.5": {WinLess: shared.Odd{Value: 1.7}, WinMore: shared.Odd{Value: 1.8}},
		"2.5": {WinLess: shared.Odd{Value: 1.13}, WinMore: shared.Odd{Value: 3.75}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 9.2}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch2SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch4SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"2.5": {WinLess: shared.Odd{Value: 1.4}, WinMore: shared.Odd{Value: 2.24}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch5SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.33}, WinMore: shared.Odd{Value: 1.37}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch6SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"2.5": {WinLess: shared.Odd{Value: 2.15}, WinMore: shared.Odd{Value: 1.47}},
		"3.5": {WinLess: shared.Odd{Value: 1.22}, WinMore: shared.Odd{Value: 3.15}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch7SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.05}, WinMore: shared.Odd{Value: 1.52}},
		"1.5": {WinLess: shared.Odd{Value: 1.13}, WinMore: shared.Odd{Value: 3.75}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 10}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch8SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 3.25}, WinMore: shared.Odd{Value: 1.19}},
		"1.5": {WinLess: shared.Odd{Value: 1.42}, WinMore: shared.Odd{Value: 2.25}},
		"2.5": {WinLess: shared.Odd{Value: 1.04}, WinMore: shared.Odd{Value: 5.4}},
		"3.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 15}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch2Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch4Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.75}, WinMore: shared.Odd{Value: 1.7}},
		"1.5": {WinLess: shared.Odd{Value: 1.09}, WinMore: shared.Odd{Value: 4.1}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 6.25}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch5Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.47}, WinMore: shared.Odd{Value: 2.08}},
		"1.5": {WinLess: shared.Odd{Value: 1.02}, WinMore: shared.Odd{Value: 5.6}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 6.25}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch6Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch7Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 20}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch8Time1FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.77}, WinMore: shared.Odd{Value: 1.7}},
		"1.5": {WinLess: shared.Odd{Value: 1.04}, WinMore: shared.Odd{Value: 5.2}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch1Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch2Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch4Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.15}, WinMore: shared.Odd{Value: 1.44}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch5Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.3}, WinMore: shared.Odd{Value: 2.56}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch6Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch7Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.26}, WinMore: shared.Odd{Value: 3.05}},
		"1.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 13}},
		"2.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 29}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch8Time1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.55}, WinMore: shared.Odd{Value: 1.95}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch8Time2FirstTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.15}, WinMore: shared.Odd{Value: 1.45}},
		"1.5": {WinLess: shared.Odd{Value: 1.14}, WinMore: shared.Odd{Value: 3.6}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "Time1FirstTeamTotals")
}

func TestFootballMatch8Time2SecondTeamTotals(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.82}, WinMore: shared.Odd{Value: 1.65}},
		"1.5": {WinLess: shared.Odd{Value: 1.06}, WinMore: shared.Odd{Value: 4.7}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "Time1SecondTeamTotals")
}

func TestFootballMatch1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile1Name, footballMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	// current score = 1:0
	expected := map[string]*shared.WinHandicap{
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.11}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.36}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.1}},
		"0.5":  {Win1: shared.Odd{Value: 1.04}, Win2: shared.Odd{Value: 4.5}},
		"0.0":  {Win1: shared.Odd{Value: 1.04}, Win2: shared.Odd{Value: 8.4}},
		"-1.5": {Win1: shared.Odd{Value: 1.72}, Win2: shared.Odd{Value: 29.}},
		"-2.5": {Win1: shared.Odd{Value: 3.2}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 7.}, Win2: shared.Odd{Value: 0.}},
		"-4.5": {Win1: shared.Odd{Value: 15.}, Win2: shared.Odd{Value: 0.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile2Name, footballMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	// score = 2:0
	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.5}},
		"0.0":  {Win1: shared.Odd{Value: 7.8}, Win2: shared.Odd{Value: 1.01}},
		"0.5":  {Win1: shared.Odd{Value: 6.}, Win2: shared.Odd{Value: 1.02}},
		"1.5":  {Win1: shared.Odd{Value: 2.62}, Win2: shared.Odd{Value: 0.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch3Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile3Name, footballMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	// current score = 2:1
	expected := map[string]*shared.WinHandicap{
		"-3.5": {Win1: shared.Odd{Value: 51.}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 23.}, Win2: shared.Odd{Value: 41.}},
		"-1.5": {Win1: shared.Odd{Value: 5.5}, Win2: shared.Odd{Value: 23.}},
		"0.0":  {Win1: shared.Odd{Value: 1.16}, Win2: shared.Odd{Value: 4.6}},
		"0.5":  {Win1: shared.Odd{Value: 1.11}, Win2: shared.Odd{Value: 2.25}},
		"1.5":  {Win1: shared.Odd{Value: 1.}, Win2: shared.Odd{Value: 1.16}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.01}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch4Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile4Name, footballMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 3.}},
		"-0.5": {Win1: shared.Odd{Value: 3.2}, Win2: shared.Odd{Value: 1.83}},
		"0.0":  {Win1: shared.Odd{Value: 2.45}, Win2: shared.Odd{Value: 1.4}},
		"0.5":  {Win1: shared.Odd{Value: 1.9}, Win2: shared.Odd{Value: 1.3}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch5Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: 3.6}, Win2: shared.Odd{Value: 0.}},
		"-0.5": {Win1: shared.Odd{Value: 1.85}, Win2: shared.Odd{Value: 3.4}},  // "REST OF THE MATCH"
		"0.0":  {Win1: shared.Odd{Value: 1.4}, Win2: shared.Odd{Value: 2.45}},  // "DRAW NO BET"
		"0.5":  {Win1: shared.Odd{Value: 1.28}, Win2: shared.Odd{Value: 1.72}}, // +"DOUBLE CHANCE"
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch6Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile6Name, footballMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-5.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 27.}},
		"-4.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 12.}},
		"-3.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 4.2}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.75}},
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.05}},
		"0.0":  {Win1: shared.Odd{Value: 7.25}, Win2: shared.Odd{Value: 1.}},
		"0.5":  {Win1: shared.Odd{Value: 7.}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 1.85}, Win2: shared.Odd{Value: 0.}},
		"1.5":  {Win1: shared.Odd{Value: 8.}, Win2: shared.Odd{Value: 0.}},
		"3.5":  {Win1: shared.Odd{Value: 1.16}, Win2: shared.Odd{Value: 0.}},
		"4.5":  {Win1: shared.Odd{Value: 1.02}, Win2: shared.Odd{Value: 0.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch7Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 7.5}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 3.35}, Win2: shared.Odd{Value: 10}},
		"-0.5": {Win1: shared.Odd{Value: 1.75}, Win2: shared.Odd{Value: 4.}},
		"0.0":  {Win1: shared.Odd{Value: 1.25}, Win2: shared.Odd{Value: 2.85}},
		"0.5":  {Win1: shared.Odd{Value: 1.14}, Win2: shared.Odd{Value: 1.8}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.21}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch8Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 8.6}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 3.75}, Win2: shared.Odd{Value: 6.2}},
		"0.0":  {Win1: shared.Odd{Value: 1.55}, Win2: shared.Odd{Value: 2.15}},
		"0.5":  {Win1: shared.Odd{Value: 1.28}, Win2: shared.Odd{Value: 1.55}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.11}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch5Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"-0.5": {Win1: shared.Odd{Value: 3.}, Win2: shared.Odd{Value: 4.33}},
		"0.0":  {Win1: shared.Odd{Value: 1.53}, Win2: shared.Odd{Value: 2.15}},
		"0.5":  {Win1: shared.Odd{Value: 1.12}, Win2: shared.Odd{Value: 1.3}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch5Time2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile5Name, footballMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"0.0": {Win1: shared.Odd{Value: 1.48}, Win2: shared.Odd{Value: 2.25}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch7Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile7Name, footballMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: 9.}, Win2: shared.Odd{Value: 20.}},
		"0.0":  {Win1: shared.Odd{Value: 1.34}, Win2: shared.Odd{Value: 2.5}},
		"0.5":  {Win1: shared.Odd{Value: 1.09}, Win2: shared.Odd{Value: 1.34}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch8Time1Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"0.0":  {Win1: shared.Odd{Value: 1.55}, Win2: shared.Odd{Value: 2.}},
		"0.5":  {Win1: shared.Odd{Value: 1.18}, Win2: shared.Odd{Value: 1.32}},
		"-1.5": {Win1: shared.Odd{Value: 7.6}, Win2: shared.Odd{Value: 11.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch8Time2Handicap(t *testing.T) {
	t.Parallel()

	match := suite.GetLadbrokesMatch(t, footballFile8Name, footballMatch8Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 17.}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 6.}, Win2: shared.Odd{Value: 9.}},
		"0.0":  {Win1: shared.Odd{Value: 1.53}, Win2: shared.Odd{Value: 2.}},
		"0.5":  {Win1: shared.Odd{Value: 1.21}, Win2: shared.Odd{Value: 1.37}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.02}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}
