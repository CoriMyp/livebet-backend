package parse

const (
	Match = 0
	Time1 = 1
	Time2 = 2

	PeriodFromOrder = -1

	Quarter1   = 1
	Quarter2   = 2
	Quarter3   = 3
	Quarter4   = 4
	FirstHalf  = 5
	SecondHalf = 6
)

var (
	footballMappings = map[string]int{
		"Full Time": Match,
		"Half Time": Time1,
		"1st Half":  Time1,
		"2nd Half":  Time2,
	}

	tennisMappings = map[string]int{
		"Match Odds": Match,
		"Set 1":      1,
		"Set 2":      2,
		"Set 3":      3,
		"Set 4":      4,
		"Set 5":      5,
	}

	basketballMappings = map[string]int{
		"Moneyline - Including Overtime": Match,
		"Including Overtime":             Match,

		"Quarter 1": Quarter1,
		"Quarter 2": Quarter2,
		"Quarter 3": Quarter3,
		"Quarter 4": Quarter4,
		"1st Half":  FirstHalf,
		"2nd Half":  SecondHalf,
	}

	totalsMappings = map[string]int{
		"Total Goals":            Match,
		"Total Goals - 1st Half": Time1,
		"Total Goals - 2nd Half": Time2,

		"Total": PeriodFromOrder,

		// Basketball
		"Total Points - Including Overtime": Match,
		//
		"Total Points - Quarter 1": Quarter1,
		"Total Points - Quarter 2": Quarter2,
		"Total Points - Quarter 3": Quarter3,
		"Total Points - Quarter 4": Quarter4,
		//
		"Total Points - 1st Half": FirstHalf,
		"Total Points - 2nd Half": SecondHalf,
	}

	handicapMappings = map[string]int{
		"Handicap":            Match,
		"Handicap - 1st Half": Time1,
		"Handicap - 2nd Half": Time2,
	}

	handicapBasketballMappings = map[string]int{
		"Point Spread - Including Overtime": Match,

		"Handicap - Quarter 1": Quarter1,
		"Handicap - Quarter 2": Quarter2,
		"Handicap - Quarter 3": Quarter3,
		"Handicap - Quarter 4": Quarter4,
		//
		"Handicap - 1st Half": FirstHalf,
		"Handicap - 2nd Half": SecondHalf,
	}
)
