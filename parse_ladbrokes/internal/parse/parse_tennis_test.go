package parse

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"livebets/parse_ladbrokes/internal/parse/suite"
	"livebets/shared"
	"strconv"
	"testing"
)

const (
	// Теннисный матч, в котором идет SET1
	tennisFile1Name       = "tennis_match1.json"
	tennisMatch1Id  int64 = 56759

	// Теннисный матч, в котором идет SET2
	tennisFile2Name       = "tennis_match2.json"
	tennisMatch2Id  int64 = 46431

	// Теннисный матч, в котором идет SET3
	tennisFile3Name       = "tennis_match3.json"
	tennisMatch3Id  int64 = 47076

	// Теннисный матч, в котором идет SET4
	tennisFile4Name       = "tennis_match4.json"
	tennisMatch4Id  int64 = 47054

	// Теннисный матч, в котором идет SET5
	tennisFile5Name       = "tennis_match5.json"
	tennisMatch5Id  int64 = 47054

	// Теннисный матч 6, v.3.0 - all bets in file
	tennisFile6Name       = "tennis_match6.json"
	tennisMatch6Id  int64 = 8052

	// Теннисный матч 7, prematch v.3.0 - all bets in file
	tennisFile7Name       = "tennis_match7.json"
	tennisMatch7Id  int64 = 8072
)

func TestTennisMatch1Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "felix corwin", resGame.HomeName, "HomeName")
	assert.Equal(t, "manas dhamne", resGame.AwayName, "AwayName")
	assert.Equal(t, "itf spain", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch1Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch1Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch2Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "vaidehi chaudhari", resGame.HomeName, "HomeName")
	assert.Equal(t, "tatiana barkova", resGame.AwayName, "AwayName")
	assert.Equal(t, "itf india", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 40., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 15., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch2Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch2Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch3Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "alejandro davidovich fokina", resGame.HomeName, "HomeName")
	assert.Equal(t, "felix auger aliassime", resGame.AwayName, "AwayName")
	assert.Equal(t, "australian open", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 40., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 15., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch3Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch3Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch4Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "jack draper", resGame.HomeName, "HomeName")
	assert.Equal(t, "thanasi kokkinakis", resGame.AwayName, "AwayName")
	assert.Equal(t, "australian open", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch4Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch4Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch5Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "jack draper", resGame.HomeName, "HomeName")
	assert.Equal(t, "thanasi kokkinakis", resGame.AwayName, "AwayName")
	assert.Equal(t, "australian open", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 15., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 15., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch5Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch5Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch6Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "clement chidekh", resGame.HomeName, "HomeName")
	assert.Equal(t, "adrian andreev", resGame.AwayName, "AwayName")
	assert.Equal(t, "challenger portugal", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 40., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch6Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch6Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch7Name(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	assert.Equal(t, "andrey rublev", resGame.HomeName, "HomeName")
	assert.Equal(t, "aleksandar kovacevic", resGame.AwayName, "AwayName")
	assert.Equal(t, "atp montpellier", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, tennisMatch7Id, resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(tennisMatch7Id, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
	assert.False(t, resGame.CreatedAt.IsZero(), "CreatedAt.IsZero()")
	assert.Equal(t, shared.LADBROKES, resGame.Source, "Source")
}

func TestTennisMatch1Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.7},
		Win2: shared.Odd{Value: 1.85},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch2Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 4.1},
		Win2: shared.Odd{Value: 1.13},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch3Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 4.2},
		Win2: shared.Odd{Value: 1.2},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch4Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 2.35},
		Win2: shared.Odd{Value: 1.57},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch5Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.21},
		Win2: shared.Odd{Value: 4.1},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch6Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 2.05},
		Win2: shared.Odd{Value: 1.67},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch7Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.25},
		Win2: shared.Odd{Value: 3.9},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch1Set1Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 3.4},
		Win2: shared.Odd{Value: 1.24},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set1Win1x2.Win2")
}

func TestTennisMatch2Set1Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set1Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set1Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set1Win1x2.Win2")
}

func TestTennisMatch1Set2Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.55},
		Win2: shared.Odd{Value: 2.2},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set2Win1x2.Win2")
}

func TestTennisMatch2Set2Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 2.4},
		Win2: shared.Odd{Value: 1.47},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set2Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set2Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set2Win1x2.Win2")
}

func TestTennisMatch2Set3Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[3]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.7},
		Win2: shared.Odd{Value: 1.95},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set3Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set3Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set3Win1x2.Win2")
}

func TestTennisMatch3Set3Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[3]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.1},
		Win2: shared.Odd{Value: 6.25},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set3Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set3Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set3Win1x2.Win2")
}

func TestTennisMatch3Set4Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[4]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.95},
		Win2: shared.Odd{Value: 1.8},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set4Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set4Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set4Win1x2.Win2")
}

func TestTennisMatch4Set4Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[4]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.67},
		Win2: shared.Odd{Value: 2.1},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set4Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set4Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set4Win1x2.Win2")
}

func TestTennisMatch4Set5Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[5]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.33},
		Win2: shared.Odd{Value: 3.15},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch5Set5Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[5]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.21},
		Win2: shared.Odd{Value: 4.1},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch6Set2Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.41},
		Win2: shared.Odd{Value: 2.65},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch6Set3Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[3]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.38},
		Win2: shared.Odd{Value: 2.75},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch7Set1Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.36},
		Win2: shared.Odd{Value: 3.05},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch7Set2Win1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.37},
		Win2: shared.Odd{Value: 3.05},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Set5Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Set5Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Set5Win1x2.Win2")
}

func TestTennisMatch1GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile1Name, tennisMatch1Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]
	expected := map[string]*shared.Win1x2Struct{
		"7": {Win1: shared.Odd{Value: 1.26}, Win2: shared.Odd{Value: 2.9}},
		"8": {Win1: shared.Odd{Value: 2.4}, Win2: shared.Odd{Value: 1.39}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set1Game")
}

func TestTennisMatch2GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile2Name, tennisMatch2Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := map[string]*shared.Win1x2Struct{
		"8": {Win1: shared.Odd{Value: 1.03}, Win2: shared.Odd{Value: 5.75}},
		"9": {Win1: shared.Odd{Value: 2.1}, Win2: shared.Odd{Value: 1.5}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set2Game")
}

func TestTennisMatch3GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[3]
	expected := map[string]*shared.Win1x2Struct{
		"8": {Win1: shared.Odd{Value: 1.}, Win2: shared.Odd{Value: 15.}},
		"9": {Win1: shared.Odd{Value: 4.7}, Win2: shared.Odd{Value: 1.14}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set1Game")
}

func TestTennisMatch4GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[4]
	expected := map[string]*shared.Win1x2Struct{
		"11": {Win1: shared.Odd{Value: 1.14}, Win2: shared.Odd{Value: 4.7}},
		"12": {Win1: shared.Odd{Value: 4.}, Win2: shared.Odd{Value: 1.19}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set4Game")
}

func TestTennisMatch5GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[5]
	expected := map[string]*shared.Win1x2Struct{
		"2": {Win1: shared.Odd{Value: 2.7}, Win2: shared.Odd{Value: 1.39}},
		"3": {Win1: shared.Odd{Value: 1.08}, Win2: shared.Odd{Value: 6.}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set5Game")
}

func TestTennisMatch6GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := map[string]*shared.Win1x2Struct{
		"7": {Win1: shared.Odd{Value: 1.}, Win2: shared.Odd{Value: 20.}},
		"8": {Win1: shared.Odd{Value: 2.9}, Win2: shared.Odd{Value: 1.33}},
	}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set2Game")
}

func TestTennisMatch7GamesWin1x2(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]
	expected := map[string]*shared.Win1x2Struct{}

	suite.CheckGamesWin1x2(t, expected, period.Games, "Set2Game")
}

func TestTennisMatch3Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"46.5": {WinLess: shared.Odd{Value: 2.15}, WinMore: shared.Odd{Value: 1.65}},
		"47.5": {WinLess: shared.Odd{Value: 2.05}, WinMore: shared.Odd{Value: 1.67}},
		"48.5": {WinLess: shared.Odd{Value: 1.85}, WinMore: shared.Odd{Value: 1.85}},
	}
	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch4Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"44.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.67}},
		"45.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.67}},
		"46.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.67}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch5Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]
	require.Equal(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch6Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"27.5": {WinLess: shared.Odd{Value: 2.05}, WinMore: shared.Odd{Value: 1.6}},
		"28.5": {WinLess: shared.Odd{Value: 1.8}, WinMore: shared.Odd{Value: 1.85}},
		"29.5": {WinLess: shared.Odd{Value: 1.47}, WinMore: shared.Odd{Value: 2.4}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch7Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"18.5": {WinLess: shared.Odd{Value: 4.8}, WinMore: shared.Odd{Value: 1.16}},
		"19.5": {WinLess: shared.Odd{Value: 3.4}, WinMore: shared.Odd{Value: 1.29}},
		"20.5": {WinLess: shared.Odd{Value: 2.65}, WinMore: shared.Odd{Value: 1.45}},
		"21.5": {WinLess: shared.Odd{Value: 2.29}, WinMore: shared.Odd{Value: 1.58}},
		"22.5": {WinLess: shared.Odd{Value: 1.87}, WinMore: shared.Odd{Value: 1.86}},
		"23.5": {WinLess: shared.Odd{Value: 1.64}, WinMore: shared.Odd{Value: 2.18}},
		"24.5": {WinLess: shared.Odd{Value: 1.62}, WinMore: shared.Odd{Value: 2.22}},
		"25.5": {WinLess: shared.Odd{Value: 1.53}, WinMore: shared.Odd{Value: 2.39}},
		"26.5": {WinLess: shared.Odd{Value: 1.42}, WinMore: shared.Odd{Value: 2.7}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch3Set3Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[3]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET3 totals")

	expected := map[string]*shared.WinLessMore{
		"9.5":  {WinLess: shared.Odd{Value: 4.9}, WinMore: shared.Odd{Value: 1.13}},
		"10.5": {WinLess: shared.Odd{Value: 1.19}, WinMore: shared.Odd{Value: 4.}},
		"11.5": {WinLess: shared.Odd{Value: 1.19}, WinMore: shared.Odd{Value: 4.}},
		"12.5": {WinLess: shared.Odd{Value: 1.09}, WinMore: shared.Odd{Value: 6.}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Set3Totals")
}

func TestTennisMatch4Set4Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[4]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET4 totals")

	expected := map[string]*shared.WinLessMore{
		"12.5": {WinLess: shared.Odd{Value: 2.8}, WinMore: shared.Odd{Value: 1.36}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Set4Totals")
}

func TestTennisMatch5Set5Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[5]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET5 totals")

	expected := map[string]*shared.WinLessMore{
		"7.5":  {WinLess: shared.Odd{Value: 5.5}, WinMore: shared.Odd{Value: 1.1}},
		"8.5":  {WinLess: shared.Odd{Value: 3.4}, WinMore: shared.Odd{Value: 1.26}},
		"9.5":  {WinLess: shared.Odd{Value: 1.65}, WinMore: shared.Odd{Value: 2.1}},
		"10.5": {WinLess: shared.Odd{Value: 1.26}, WinMore: shared.Odd{Value: 3.4}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Set5Totals")
}

func TestTennisMatch6Set2Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[2]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET2 totals")

	expected := map[string]*shared.WinLessMore{
		"9.5":  {WinLess: shared.Odd{Value: 3.7}, WinMore: shared.Odd{Value: 1.19}},
		"10.5": {WinLess: shared.Odd{Value: 1.7}, WinMore: shared.Odd{Value: 1.95}},
		"11.5": {WinLess: shared.Odd{Value: 1.7}, WinMore: shared.Odd{Value: 1.95}},
		"12.5": {WinLess: shared.Odd{Value: 1.27}, WinMore: shared.Odd{Value: 3.1}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Set2Totals")
}

func TestTennisMatch7Set1Totals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	require.NotEqual(t, 0, len(period.Totals), "There are no SET1 totals")

	expected := map[string]*shared.WinLessMore{
		"8.5":  {WinLess: shared.Odd{Value: 4.4}, WinMore: shared.Odd{Value: 1.13}},
		"9.5":  {WinLess: shared.Odd{Value: 2.21}, WinMore: shared.Odd{Value: 1.52}},
		"10.5": {WinLess: shared.Odd{Value: 1.41}, WinMore: shared.Odd{Value: 2.49}},
	}

	suite.CheckTotals(t, expected, period.Totals, "Set1Totals")
}

func TestTennisMatch7FirstTeamTotals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.FirstTeamTotals), "There are no FirstTeam totals")

	expected := map[string]*shared.WinLessMore{
		"12.5": {WinLess: shared.Odd{Value: 2.23}, WinMore: shared.Odd{Value: 1.51}},
	}

	suite.CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestTennisMatch7SecondTeamTotals(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.SecondTeamTotals), "There are no SecondTeam totals")

	expected := map[string]*shared.WinLessMore{
		"10.5": {WinLess: shared.Odd{Value: 1.82}, WinMore: shared.Odd{Value: 1.78}},
	}

	suite.CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestTennisMatch3Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile3Name, tennisMatch3Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"2.5":  {Win1: shared.Odd{Value: 1.52}, Win2: shared.Odd{Value: 0.}},
		"1.5":  {Win1: shared.Odd{Value: 1.85}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 2.65}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.3}},
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.85}},
		"-0.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.41}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch4Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile4Name, tennisMatch4Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"2.5":  {Win1: shared.Odd{Value: 1.17}, Win2: shared.Odd{Value: 0.}},
		"1.5":  {Win1: shared.Odd{Value: 1.95}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 2.2}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 4.2}},
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.7}},
		"-0.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.57}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch5Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile5Name, tennisMatch5Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 1.39}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 1.75}, Win2: shared.Odd{Value: 0.}},
		"-4.5": {Win1: shared.Odd{Value: 3.6}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.7}},
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.95}},
		"4.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.23}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch6Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile6Name, tennisMatch6Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-4.5": {Win1: shared.Odd{Value: 7.75}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.1}},
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.8}},
		"-0.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.67}},
		"0.5":  {Win1: shared.Odd{Value: 1.95}, Win2: shared.Odd{Value: 0.}},
		"1.5":  {Win1: shared.Odd{Value: 1.8}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 1.57}, Win2: shared.Odd{Value: 0.}},
		"4.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.02}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch7Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 1.47}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 1.79}, Win2: shared.Odd{Value: 0.}},
		"-4.5": {Win1: shared.Odd{Value: 2.5}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.45}},
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.88}},
		"4.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.45}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch7Set1Handicap(t *testing.T) {

	match := suite.GetLadbrokesMatch(t, tennisFile7Name, tennisMatch7Id)

	resGame := LadbrokesToResponseGame(match)

	period := resGame.Periods[1]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 2.75}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 1.67}, Win2: shared.Odd{Value: 3.9}},
		"1.5":  {Win1: shared.Odd{Value: 1.17}, Win2: shared.Odd{Value: 1.96}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.34}},
	}

	suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}
