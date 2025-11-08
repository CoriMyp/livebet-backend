package parse

import (
	"github.com/stretchr/testify/assert"
	"livebets/parse_sbbet/internal/parse/suite"
	"livebets/shared"
	"strconv"
	"testing"
)

const (
	// Футбольный матч1
	footballFile1Name       = "football_match1.json"
	footballMatch1Id  int64 = 6056235
	// Футбольный матч2
	footballFile2Name       = "football_match2.json"
	footballMatch2Id  int64 = 11174143
	// Футбольный матч3
	footballFile3Name       = "football_match3.json"
	footballMatch3Id  int64 = 11335344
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

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	assert.Equal(t, "olimpia", resGame.HomeName, "HomeName")
	assert.Equal(t, "lobos upnfm", resGame.AwayName, "AwayName")
	assert.Equal(t, "", resGame.LeagueName, "LeagueName")

	assert.Equal(t, footballMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(footballMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.SBBET, resGame.Source, "Source")
}

func TestFootballMatch1Win1x2(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.07},
		WinNone: shared.Odd{Value: 8.4},
		Win2:    shared.Odd{Value: 24.},
	}

	period := resGame.Periods[0]

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch1Time1Win1x2(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 0.},
		WinNone: shared.Odd{Value: 12.},
		Win2:    shared.Odd{Value: 70.},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Time1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Time1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Time1Win1x2.Win2")
}

func TestFootballMatch1Totals(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"1.5": {WinLess: shared.Odd{Value: 5.65}, WinMore: shared.Odd{Value: 1.07}},
		"2.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.6}},
		"3.5": {WinLess: shared.Odd{Value: 1.3}, WinMore: shared.Odd{Value: 2.95}},
		"4.5": {WinLess: shared.Odd{Value: 1.05}, WinMore: shared.Odd{Value: 6.3}},
		//"5.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 0.}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch1Time1Totals(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.5}, WinMore: shared.Odd{Value: 2.2}},
		"1.5": {WinLess: shared.Odd{Value: 1.12}, WinMore: shared.Odd{Value: 4.6}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Time1Totals")
}

/*
func TestFootballMatch1Time2Totals(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Time2Totals")
}
*/

/*
	func TestFootballMatch1FirstTeamTotals(t *testing.T) {
		t.Parallel()

		event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

		resGame := SbBetSocketEventToResponseGame(event)

		period := resGame.Periods[0]

		expected := map[string]*shared.WinLessMore{}

		suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
	}
*/
/*
func TestFootballMatch1SecondTeamTotals(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.4}, WinMore: shared.Odd{Value: 2.55}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}
*/
func TestFootballMatch1Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[0]

	// current score = 1:0
	expected := map[string]*shared.WinHandicap{
		"-0.5": {Win1: shared.Odd{Value: 1.4}, Win2: shared.Odd{Value: 8.6}},
		"-1.5": {Win1: shared.Odd{Value: 1.5}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 6.1}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch1Time1Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"-0.5": {Win1: shared.Odd{Value: 2.85}, Win2: shared.Odd{Value: 11.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

/*
func TestFootballMatch2Time1Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile2Name, footballMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 5.3334}},
		"-0.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.2}},
		"0.5":  {Win1: shared.Odd{Value: 3.75}, Win2: shared.Odd{Value: 1.}},
		"1.5":  {Win1: shared.Odd{Value: 1.1}, Win2: shared.Odd{Value: 0.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch3Time1Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile3Name, footballMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 8.}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 1.0625}, Win2: shared.Odd{Value: 0.}},
		"0.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 10.}},
		"0.5":  {Win1: shared.Odd{Value: 1.}, Win2: shared.Odd{Value: 12.}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 7.}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch1Time2Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile1Name, footballMatch1Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch2Time2Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile2Name, footballMatch2Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"0.0": {Win1: shared.Odd{Value: 1.5}, Win2: shared.Odd{Value: 2.3}},
		"0.5": {Win1: shared.Odd{Value: 1.1539}, Win2: shared.Odd{Value: 1.4167}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballMatch3Time2Handicap(t *testing.T) {
	t.Parallel()

	event := suite.GetSbBetMatch(t, footballFile3Name, footballMatch3Id)

	resGame := SbBetSocketEventToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"-0.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.9}},
		"0.0":  {Win1: shared.Odd{Value: 1.9}, Win2: shared.Odd{Value: 1.8}},
		"0.5":  {Win1: shared.Odd{Value: 1.3637}, Win2: shared.Odd{Value: 1.3077}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}
*/
