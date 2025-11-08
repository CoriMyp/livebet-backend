package parse

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"livebets/shared"
	"strconv"
	"testing"
)

const (
	// Теннисный матч
	tennis1 = "tennis"
)

func TestTennisMatch1Name(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	assert.Equal(t, "daniil medvedev", resGame.HomeName, "HomeName")
	assert.Equal(t, "tallon griekspoor", resGame.AwayName, "AwayName")
	assert.Equal(t, "atp dubai", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, int64(1605232608), resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(1605232608, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.TENNIS, resGame.SportName, "SportName")
}

func TestTennisMatch1Win1x2(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.301},
		Win2: shared.Odd{Value: 3.9},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch1Set1Win1x2(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1: shared.Odd{Value: 1.476},
		Win2: shared.Odd{Value: 2.84},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestTennisMatch1Totals(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"18.5": {WinLess: shared.Odd{Value: 4.87}, WinMore: shared.Odd{Value: 1.194}},
		"20.5": {WinLess: shared.Odd{Value: 2.63}, WinMore: shared.Odd{Value: 1.51}},
		"22.5": {WinLess: shared.Odd{Value: 1.917}, WinMore: shared.Odd{Value: 1.917}},
		"24.5": {WinLess: shared.Odd{Value: 1.632}, WinMore: shared.Odd{Value: 2.32}},
		"26.5": {WinLess: shared.Odd{Value: 1.446}, WinMore: shared.Odd{Value: 2.85}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch1Set1Totals(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[1]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"8.5":  {WinLess: shared.Odd{Value: 4.96}, WinMore: shared.Odd{Value: 1.176}},
		"10.5": {WinLess: shared.Odd{Value: 1.44}, WinMore: shared.Odd{Value: 2.79}},
		"12.5": {WinLess: shared.Odd{Value: 1.276}, WinMore: shared.Odd{Value: 3.71}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestTennisMatch1Handicap(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-5.5": {Win1: shared.Odd{Value: 4.25}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 1.934}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 1.408}, Win2: shared.Odd{Value: 4.42}},
		"1.5":  {Win1: shared.Odd{Value: 1.224}, Win2: shared.Odd{Value: 3.01}},
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.9}},
		"5.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.237}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestTennisMatch1Set1Handicap(t *testing.T) {

	resGame := GetTennisMatch(t, tennis1)

	period := resGame.Periods[1]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")
	expecteds := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: 1.84}, Win2: shared.Odd{Value: 3.76}},
		"1.5":  {Win1: shared.Odd{Value: 1.271}, Win2: shared.Odd{Value: 1.961}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

/*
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

	suite.suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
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

	suite.suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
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

	suite.suite.CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}
*/
