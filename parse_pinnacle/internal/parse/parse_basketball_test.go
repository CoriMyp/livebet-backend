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
	basketball1 = "basketball"
)

func TestBasketballMatch1Name(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	assert.Equal(t, "bertrange", resGame.HomeName, "HomeName")
	assert.Equal(t, "amicale steesel", resGame.AwayName, "AwayName")
	assert.Equal(t, "luxembourg nationale 1", resGame.LeagueName, "LeagueName")

	assert.Equal(t, 0., resGame.HomeScore, "HomeScore")
	assert.Equal(t, 0., resGame.AwayScore, "AwayScore")

	assert.Equal(t, int64(1606607302), resGame.Pid, "Pid")
	assert.Equal(t, strconv.FormatInt(1606607302, 10), resGame.MatchId, "MatchId")

	assert.Equal(t, shared.BASKETBALL, resGame.SportName, "SportName")
}

func TestBasketballMatch1Win1x2(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[0]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 2.52},
		WinNone: shared.Odd{Value: 0},
		Win2:    shared.Odd{Value: 1.487},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestBasketballMatch1Half1Win1x2(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[5]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.176},
		WinNone: shared.Odd{Value: 0},
		Win2:    shared.Odd{Value: 4.54},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestBasketballMatch1Set1Win1x2(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[1]

	expected := shared.Win1x2Struct{}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestBasketballMatch1Set2Win1x2(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[2]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 1.026},
		WinNone: shared.Odd{Value: 0},
		Win2:    shared.Odd{Value: 13.52},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestBasketballMatch1Set3Win1x2(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[3]

	expected := shared.Win1x2Struct{
		Win1:    shared.Odd{Value: 3.14},
		WinNone: shared.Odd{Value: 0},
		Win2:    shared.Odd{Value: 1.328},
	}

	assert.Equal(t, expected.Win1, period.Win1x2.Win1, "Win1x2.Win1")
	assert.Equal(t, expected.WinNone, period.Win1x2.WinNone, "Win1x2.WinNone")
	assert.Equal(t, expected.Win2, period.Win1x2.Win2, "Win1x2.Win2")
}

func TestBasketballMatch1Totals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"194.5": {WinLess: shared.Odd{Value: 2.04}, WinMore: shared.Odd{Value: 1.704}},
		"195.0": {WinLess: shared.Odd{Value: 1.99}, WinMore: shared.Odd{Value: 1.751}},
		"195.5": {WinLess: shared.Odd{Value: 1.934}, WinMore: shared.Odd{Value: 1.806}},
		"196.0": {WinLess: shared.Odd{Value: 1.884}, WinMore: shared.Odd{Value: 1.854}},
		"196.5": {WinLess: shared.Odd{Value: 1.833}, WinMore: shared.Odd{Value: 1.9}},
		"197.0": {WinLess: shared.Odd{Value: 1.775}, WinMore: shared.Odd{Value: 1.961}},
		"197.5": {WinLess: shared.Odd{Value: 1.729}, WinMore: shared.Odd{Value: 2.01}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestBasketballMatch1Half1Totals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[5]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"109.5": {WinLess: shared.Odd{Value: 2.33}, WinMore: shared.Odd{Value: 1.549}},
		"109.0": {WinLess: shared.Odd{Value: 2.71}, WinMore: shared.Odd{Value: 1.413}},
		"110.5": {WinLess: shared.Odd{Value: 1.917}, WinMore: shared.Odd{Value: 1.826}},
		"110.0": {WinLess: shared.Odd{Value: 2.13}, WinMore: shared.Odd{Value: 1.662}},
		"111.0": {WinLess: shared.Odd{Value: 1.74}, WinMore: shared.Odd{Value: 2.01}},
		"111.5": {WinLess: shared.Odd{Value: 1.613}, WinMore: shared.Odd{Value: 2.2}},
		"112.0": {WinLess: shared.Odd{Value: 1.476}, WinMore: shared.Odd{Value: 2.51}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestBasketballMatch1Set1Totals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[1]
	require.Equal(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestBasketballMatch1Set2Totals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[2]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"55.5": {WinLess: shared.Odd{Value: 1.819}, WinMore: shared.Odd{Value: 1.925}},
		"54.0": {WinLess: shared.Odd{Value: 2.56}, WinMore: shared.Odd{Value: 1.471}},
		"54.5": {WinLess: shared.Odd{Value: 2.22}, WinMore: shared.Odd{Value: 1.617}},
		"55.0": {WinLess: shared.Odd{Value: 2.01}, WinMore: shared.Odd{Value: 1.746}},
		"56.0": {WinLess: shared.Odd{Value: 1.657}, WinMore: shared.Odd{Value: 2.15}},
		"56.5": {WinLess: shared.Odd{Value: 1.549}, WinMore: shared.Odd{Value: 2.35}},
		"57.0": {WinLess: shared.Odd{Value: 1.42}, WinMore: shared.Odd{Value: 2.73}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestBasketballMatch1Set3Totals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[3]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"40.5": {WinLess: shared.Odd{Value: 2.21}, WinMore: shared.Odd{Value: 1.621}},
		"41.0": {WinLess: shared.Odd{Value: 2.11}, WinMore: shared.Odd{Value: 1.675}},
		"41.5": {WinLess: shared.Odd{Value: 2.0}, WinMore: shared.Odd{Value: 1.757}},
		"42.0": {WinLess: shared.Odd{Value: 1.909}, WinMore: shared.Odd{Value: 1.833}},
		"42.5": {WinLess: shared.Odd{Value: 1.819}, WinMore: shared.Odd{Value: 1.925}},
		"43.0": {WinLess: shared.Odd{Value: 1.735}, WinMore: shared.Odd{Value: 2.03}},
		"43.5": {WinLess: shared.Odd{Value: 1.671}, WinMore: shared.Odd{Value: 2.13}},
	}

	CheckTotals(t, expected, period.Totals, "Totals")
}

func TestBasketballMatch1FirstTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"96.5": {WinLess: shared.Odd{Value: 1.877}, WinMore: shared.Odd{Value: 1.862}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestBasketballMatch1SecondTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[0]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"99.5": {WinLess: shared.Odd{Value: 1.892}, WinMore: shared.Odd{Value: 1.847}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestBasketballMatch1Half1FirstTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[5]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"56.5": {WinLess: shared.Odd{Value: 2.1}, WinMore: shared.Odd{Value: 1.684}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestBasketballMatch1Half1SecondTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[5]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"53.5": {WinLess: shared.Odd{Value: 1.943}, WinMore: shared.Odd{Value: 1.806}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestBasketballMatch1Set2FirstTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[2]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"30.5": {WinLess: shared.Odd{Value: 2.0}, WinMore: shared.Odd{Value: 1.757}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestBasketballMatch1Set2SecondTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[2]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"24.5": {WinLess: shared.Odd{Value: 1.892}, WinMore: shared.Odd{Value: 1.847}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestBasketballMatch1Set3FirstTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[3]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"19.5": {WinLess: shared.Odd{Value: 1.769}, WinMore: shared.Odd{Value: 1.98}},
	}

	CheckTotals(t, expected, period.FirstTeamTotals, "FirstTeamTotals")
}

func TestBasketballMatch1Set3SecondTeamTotals(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[3]
	require.NotEqual(t, 0, len(period.Totals), "There are no match totals")

	expected := map[string]*shared.WinLessMore{
		"23.5": {WinLess: shared.Odd{Value: 1.775}, WinMore: shared.Odd{Value: 1.98}},
	}

	CheckTotals(t, expected, period.SecondTeamTotals, "SecondTeamTotals")
}

func TestBasketballMatch1Handicap(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[0]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"3.0":  {Win1: shared.Odd{Value: 1.98}, Win2: shared.Odd{Value: 0.}},
		"-3.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.757}},
		"4.0":  {Win1: shared.Odd{Value: 1.84}, Win2: shared.Odd{Value: 0.}},
		"-4.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.9}},
		"5.0":  {Win1: shared.Odd{Value: 1.714}, Win2: shared.Odd{Value: 0.}},
		"-5.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.04}},
		"2.5":  {Win1: shared.Odd{Value: 2.05}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.699}},
		"3.5":  {Win1: shared.Odd{Value: 1.909}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.826}},
		"4.5":  {Win1: shared.Odd{Value: 1.775}, Win2: shared.Odd{Value: 0.}},
		"-4.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.97}},
		"5.5":  {Win1: shared.Odd{Value: 1.666}, Win2: shared.Odd{Value: 0.}},
		"-5.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.1}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestBasketballMatch1Half1Handicap(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[5]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: 1.621}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.19}},
		"-3.0": {Win1: shared.Odd{Value: 1.757}, Win2: shared.Odd{Value: 0.}},
		"3.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.99}},
		"-3.5": {Win1: shared.Odd{Value: 1.943}, Win2: shared.Odd{Value: 0.}},
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.8}},
		"-4.0": {Win1: shared.Odd{Value: 2.17}, Win2: shared.Odd{Value: 0.}},
		"4.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.636}},
		"-4.5": {Win1: shared.Odd{Value: 2.37}, Win2: shared.Odd{Value: 0.}},
		"4.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.534}},
		"-5.0": {Win1: shared.Odd{Value: 2.77}, Win2: shared.Odd{Value: 0.}},
		"5.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.396}},
		"-2.0": {Win1: shared.Odd{Value: 1.476}, Win2: shared.Odd{Value: 0.}},
		"2.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.51}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestBasketballMatch1Set1Handicap(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[1]

	require.Equal(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestBasketballMatch1Set2Handicap(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[2]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"-4.5": {Win1: shared.Odd{Value: 1.423}, Win2: shared.Odd{Value: 0.}},
		"4.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.72}},
		"-5.0": {Win1: shared.Odd{Value: 1.497}, Win2: shared.Odd{Value: 0.}},
		"5.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.49}},
		"-6.5": {Win1: shared.Odd{Value: 1.97}, Win2: shared.Odd{Value: 0.}},
		"6.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.781}},
		"-5.5": {Win1: shared.Odd{Value: 1.645}, Win2: shared.Odd{Value: 0.}},
		"5.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.17}},
		"-7.5": {Win1: shared.Odd{Value: 2.42}, Win2: shared.Odd{Value: 0.}},
		"7.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.523}},
		"-7.0": {Win1: shared.Odd{Value: 2.21}, Win2: shared.Odd{Value: 0.}},
		"7.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.621}},
		"-6.0": {Win1: shared.Odd{Value: 1.781}, Win2: shared.Odd{Value: 0.}},
		"6.0":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.961}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}

func TestBasketballMatch1Set3Handicap(t *testing.T) {

	resGame := GetBasketballMatch(t, basketball1)

	period := resGame.Periods[3]

	require.NotEqual(t, 0, len(period.Handicap), "There is no Handicap")

	expecteds := map[string]*shared.WinHandicap{
		"2.5":  {Win1: shared.Odd{Value: 2.2}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.625}},
		"3.0":  {Win1: shared.Odd{Value: 2.09}, Win2: shared.Odd{Value: 0.}},
		"-3.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.689}},
		"3.5":  {Win1: shared.Odd{Value: 1.97}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.781}},
		"4.0":  {Win1: shared.Odd{Value: 1.869}, Win2: shared.Odd{Value: 0.}},
		"-4.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.869}},
		"4.5":  {Win1: shared.Odd{Value: 1.781}, Win2: shared.Odd{Value: 0.}},
		"-4.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 1.97}},
		"5.0":  {Win1: shared.Odd{Value: 1.689}, Win2: shared.Odd{Value: 0.}},
		"-5.0": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.09}},
		"5.5":  {Win1: shared.Odd{Value: 1.625}, Win2: shared.Odd{Value: 0.}},
		"-5.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: 2.2}},
	}

	CheckHandicap(t, expecteds, period.Handicap, "Handicap")
}
