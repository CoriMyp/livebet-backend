package parse

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"livebets/parse_sbbet/internal/parse/suite"
	"livebets/shared"
	"strconv"
	"testing"
)

const (
	// Теннисный матч, в котором идет SET5
	tennisFile1Name       = "tennis_match1.json"
	tennisMatch1Id  int64 = 6049929

	// Теннисный матч, в котором идет SET5
	tennisFile2Name       = "tennis_match2.json"
	tennisMatch2Id  int64 = 6049942

	// Теннисный матч, в котором идет SET1
	tennisFile3Name       = "tennis_match3.json"
	tennisMatch3Id  int64 = 6049985
)

func TestTennisMatch1Name(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	assert.Equal(t, "allen v/sziedat f", resGame.HomeName, "HomeName")
	assert.Equal(t, "dittmann g m/dellien velasco m a", resGame.AwayName, "AwayName")
	assert.Equal(t, "", resGame.LeagueName, "LeagueName")

	assert.Equal(t, tennisMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.SBBET, resGame.Source, "Source")
}

func TestTennisMatch2Name(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	assert.Equal(t, "c wong", resGame.HomeName, "HomeName")
	assert.Equal(t, "p kotov", resGame.AwayName, "AwayName")
	assert.Equal(t, "", resGame.LeagueName, "LeagueName")

	assert.Equal(t, tennisMatch2Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch2Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.SBBET, resGame.Source, "Source")
}

func TestTennisMatch3Name(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	assert.Equal(t, "h baptiste", resGame.HomeName, "HomeName")
	assert.Equal(t, "e shibahara", resGame.AwayName, "AwayName")
	assert.Equal(t, "", resGame.LeagueName, "LeagueName")

	assert.Equal(t, tennisMatch3Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch3Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.SBBET, resGame.Source, "Source")
}

func TestTennisMatch1Win1x2(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 2.45},
		Win2: shared.Odd{Value: 1.48},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch2Win1x2(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.85},
		Win2: shared.Odd{Value: 1.85},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch3Win1x2(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.28},
		Win2: shared.Odd{Value: 3.3},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch3Set1Win1x2(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.01},
		Win2: shared.Odd{Value: 10.0},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch1Totals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"32.5": {WinLess: shared.Odd{Value: 1.65}, WinMore: shared.Odd{Value: 2.05}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch2Totals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"34.5": {WinLess: shared.Odd{Value: 1.98}, WinMore: shared.Odd{Value: 1.7}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch3Totals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"19.5": {WinLess: shared.Odd{Value: 1.85}, WinMore: shared.Odd{Value: 1.85}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch3Set1Totals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"6.5":  {WinLess: shared.Odd{Value: 3.1}, WinMore: shared.Odd{Value: 1.3}},
		"7.5":  {WinLess: shared.Odd{Value: 1.3}, WinMore: shared.Odd{Value: 3.1}},
		"8.5":  {WinLess: shared.Odd{Value: 1.18}, WinMore: shared.Odd{Value: 4.15}},
		"9.5":  {WinLess: shared.Odd{Value: 1.03}, WinMore: shared.Odd{Value: 8.2}},
		"10.5": {WinLess: shared.Odd{Value: 1.}, WinMore: shared.Odd{Value: 11.5}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch1FirstTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"15.5": {WinLess: shared.Odd{Value: 1.85}, WinMore: shared.Odd{Value: 1.85}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch1SecondTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"17.5": {WinLess: shared.Odd{Value: 2.9}, WinMore: shared.Odd{Value: 1.35}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestTennisMatch2FirstTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"18.5": {WinLess: shared.Odd{Value: 2.2}, WinMore: shared.Odd{Value: 1.55}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch2SecondTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"17.5": {WinLess: shared.Odd{Value: 2.2}, WinMore: shared.Odd{Value: 1.55}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestTennisMatch3FirstTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"12.5": {WinLess: shared.Odd{Value: 1.6}, WinMore: shared.Odd{Value: 2.15}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch3SecondTeamTotals(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"6.5": {WinLess: shared.Odd{Value: 1.9}, WinMore: shared.Odd{Value: 1.8}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestTennisMatch1Handicap(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expected := map[string]*shared.WinHandicap{
		"2.5":  {Win1: shared.Odd{Value: 2.05}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.65}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestTennisMatch2Handicap(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expected := map[string]*shared.WinHandicap{
		"-0.5": {Win1: shared.Odd{Value: 1.85}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.85}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestTennisMatch3Handicap(t *testing.T) {

	event := suite.GetSbBetMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expected := map[string]*shared.WinHandicap{
		"-6.5": {Win1: shared.Odd{Value: 1.85}, Win2: shared.Odd{Value: 0.}},
		"6.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.85}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}
