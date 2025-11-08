package parse

import (
	"livebets/parse_ladbrokes/internal/entity"
	"livebets/parse_ladbrokes/internal/parse/suite"
	"livebets/shared"
	"testing"
)

const (
	const_win1 = 1.02
	const_win2 = 5.4
)

func TestFootballHandicap1_0(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "1:0",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"0.5":  {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"-1.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballHandicap2_0(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "2:0",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"1.5":  {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"-2.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballHandicap3_0(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "3:0",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"2.5":  {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballHandicap0_1(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "0:1",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballHandicap0_2(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "0:2",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-2.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"1.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestFootballHandicap0_3(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP",
				OddGroupList: []entity.OddGroup{
					{GroupName: "0:3",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-3.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"2.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDoubleChance(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DOUBLE CHANCE",
				OddGroupList: []entity.OddGroup{
					{GroupName: "DOUBLE CHANCE ",
						OddList: []entity.Odd{
							{Caption: "1X",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2*100 + 2}, // must ignore
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE",
				OddGroupList: []entity.OddGroup{
					{GroupName: "DOUBLE CHANCE ",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1*100 + 1}, // must ignor
							{Caption: "X2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE",
				OddGroupList: []entity.OddGroup{
					{GroupName: "DOUBLE CHANCE ",
						OddList: []entity.Odd{
							{Caption: "X",
								OddValue: const_win1*100 + 3}, // must ignore
							{Caption: "12",
								OddValue: const_win2*100 + 4}, // must ignore
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"0.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDoubleChanceHalf1(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DOUBLE CHANCE 1X (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 1",
						OddList: []entity.Odd{
							{Caption: "1X",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2*100 + 2}, // must ignore
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE X2 (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 1",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1*100 + 1}, // must ignor
							{Caption: "X2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE 12 (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 1",
						OddList: []entity.Odd{
							{Caption: "X",
								OddValue: const_win1*100 + 3}, // must ignore
							{Caption: "12",
								OddValue: const_win2*100 + 4}, // must ignore
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"0.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDoubleChanceHalf2(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DOUBLE CHANCE 1X (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 2",
						OddList: []entity.Odd{
							{Caption: "1X",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2*100 + 2}, // must ignore
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE X2 (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 2",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1*100 + 1}, // must ignor
							{Caption: "X2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
			{BetName: "DOUBLE CHANCE 12 (HALVES)",
				OddGroupList: []entity.OddGroup{
					{GroupName: "Half 2",
						OddList: []entity.Odd{
							{Caption: "X",
								OddValue: const_win1*100 + 3}, // must ignore
							{Caption: "12",
								OddValue: const_win2*100 + 4}, // must ignore
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"0.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDrawNoBet(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DRAW NO BET",
				OddGroupList: []entity.OddGroup{
					{GroupName: "DRAW NO BET ",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"0.0": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDrawNoBetHalf1(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DRAW NO BET - HALVES",
				OddGroupList: []entity.OddGroup{
					{GroupName: "1 HALF",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[1]

	expected := map[string]*shared.WinHandicap{
		"0.0": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestDrawNoBetHalf2(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "DRAW NO BET - HALVES",
				OddGroupList: []entity.OddGroup{
					{GroupName: "2 HALF",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[2]

	expected := map[string]*shared.WinHandicap{
		"0.0": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestRestOfTheMatch(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 1, // Football
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "REST OF THE MATCH",
				OddGroupList: []entity.OddGroup{
					{GroupName: "(2 - 1)",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "X",
								OddValue: const_win1*100 + 25}, // must ignore
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-1.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"0.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")
}

func TestTennisHandicapPlus(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 3, // Tennis
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP GAMES",
				OddGroupList: []entity.OddGroup{
					{GroupName: "(Player 2) + 3.5",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "X",
								OddValue: const_win1*100 + 25}, // must ignore
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"-3.5": {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"3.5":  {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")

}

func TestTennisHandicapMinus(t *testing.T) {

	event := entity.Event{
		EventInfo: entity.EventInfo{
			SportId: 3, // Tennis
		},
		BetGroupList: []entity.BetGroup{
			{BetName: "HANDICAP GAMES",
				OddGroupList: []entity.OddGroup{
					{GroupName: "(Player 2) -3.5",
						OddList: []entity.Odd{
							{Caption: "1",
								OddValue: const_win1 * 100},
							{Caption: "X",
								OddValue: const_win1*100 + 25}, // must ignore
							{Caption: "2",
								OddValue: const_win2 * 100},
						},
					},
				},
			},
		},
	}

	resGame := LadbrokesToResponseGame(event)

	period := resGame.Periods[0]

	expected := map[string]*shared.WinHandicap{
		"3.5":  {Win1: shared.Odd{Value: const_win1}, Win2: shared.Odd{Value: 0.}},
		"-3.5": {Win1: shared.Odd{Value: 0.}, Win2: shared.Odd{Value: const_win2}},
	}

	suite.CheckHandicap(t, expected, period.Handicap, "Handicap")

}
