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
	football_all    = "football_all"
	football_match1 = 1607623816
)

func TestFootballMatch1Name(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	assert.Equal(t, "el qanah", resGame.HomeName, "HomeName")
	assert.Equal(t, "abu qair semad", resGame.AwayName, "AwayName")
	assert.Equal(t, "egypt 2nd division a", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, int64(football_match1), resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(football_match1, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.SOCCER, resGame.SportName, "SportName")
}

func TestFootballMatch1Win1x2(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 3.5},
		WinNone: shared.Odd{Value: 2.87},
		Win2:    shared.Odd{Value: 2.29},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch1Time1Win1x2(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 4.26},
		WinNone: shared.Odd{Value: 1.847},
		Win2:    shared.Odd{Value: 3.14},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch1Time2Win1x2(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[2]

	expected := shared.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestFootballMatch1Totals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"1.25": {WinLess: shared.Odd{Value: 2.78}, WinMore: shared.Odd{Value: 1.425}},
		"1.5":  {WinLess: shared.Odd{Value: 2.21}, WinMore: shared.Odd{Value: 1.653}},
		"1.75": {WinLess: shared.Odd{Value: 1.934}, WinMore: shared.Odd{Value: 1.862}},
		"2.0":  {WinLess: shared.Odd{Value: 1.653}, WinMore: shared.Odd{Value: 2.21}},
		"2.25": {WinLess: shared.Odd{Value: 1.492}, WinMore: shared.Odd{Value: 2.56}},
		"2.5":  {WinLess: shared.Odd{Value: 1.373}, WinMore: shared.Odd{Value: 2.86}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch1Time1Totals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[1]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"0.75": {WinLess: shared.Odd{Value: 1.787}, WinMore: shared.Odd{Value: 2.}},
		"0.5":  {WinLess: shared.Odd{Value: 2.15}, WinMore: shared.Odd{Value: 1.675}},
		"1.0":  {WinLess: shared.Odd{Value: 1.404}, WinMore: shared.Odd{Value: 2.85}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch1Time2Totals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[2]
	require.Equal(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestFootballMatch1FirstTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.19}, WinMore: shared.Odd{Value: 1.653}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1SecondTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 2.81}, WinMore: shared.Odd{Value: 1.414}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch1Time1FirstTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[1]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.362}, WinMore: shared.Odd{Value: 2.96}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1Time1SecondTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[1]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"0.5": {WinLess: shared.Odd{Value: 1.526}, WinMore: shared.Odd{Value: 2.41}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch1Time2FirstTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[2]
	require.Equal(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestFootballMatch1Time2SecondTeamTotals(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[2]
	require.Equal(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestFootballMatch1Handicap(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"0.5":   {Win1: shared.Odd{Value: 1.625}, Win2: shared.Odd{Value: 1.31}},
		"0.0":   {Win1: shared.Odd{Value: 2.4}, Win2: shared.Odd{Value: 1.571}},
		"0.75":  {Win1: shared.Odd{Value: 1.427}, Win2: shared.Odd{Value: 0.}},
		"-0.75": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.84}},
		"0.25":  {Win1: shared.Odd{Value: 1.877}, Win2: shared.Odd{Value: 1.404}},
		"-0.25": {Win1: shared.Odd{Value: 2.929}, Win2: shared.Odd{Value: 1.943}},
		"-0.5":  {Win1: shared.Odd{Value: 3.44}, Win2: shared.Odd{Value: 2.29}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestFootballMatch1Time1Handicap(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[1]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"0.5":   {Win1: shared.Odd{Value: 1.346}, Win2: shared.Odd{Value: 0.}},
		"0.0":   {Win1: shared.Odd{Value: 2.26}, Win2: shared.Odd{Value: 1.625}},
		"0.25":  {Win1: shared.Odd{Value: 1.552}, Win2: shared.Odd{Value: 0.}},
		"-0.25": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.42}},
		"-0.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 3.17}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestFootballMatch1Time2Handicap(t *testing.T) {

	resGame := getResGame(t, football_all, football_match1)

	period := resGame.Periods[2]

	require.Equal(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}
