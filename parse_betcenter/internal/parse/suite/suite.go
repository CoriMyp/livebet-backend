package suite

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"livebets/parse_betcenter/internal/entity"
	"os"
	"path"
	"testing"
)

const jsonPath = "test_json"

func getFile(fileName string) ([]byte, error) {
	fullFileName := path.Join(jsonPath, fileName)

	return os.ReadFile(fullFileName)
}

func CheckTotals(t *testing.T, expectedTotals, totals map[string]*entity.WinLessMore, caption string) {
	assert.Equal(t, len(expectedTotals), len(totals), "len("+caption+")")

	for key, total := range totals {
		expected, ok := expectedTotals[key]
		if !ok {
			expected = &entity.WinLessMore{}
		}
		assert.Equal(t, expected.WinLess, total.WinLess, caption+".WinLess <"+key)
		assert.Equal(t, expected.WinMore, total.WinMore, caption+".WinMore >"+key)
	}
}

func CheckHandicap(t *testing.T, expectedHandicap, matchHandicap map[string]*entity.WinHandicap, caption string) {
	assert.Equal(t, len(expectedHandicap), len(matchHandicap), "len("+caption+")")

	for key, handicap := range matchHandicap {
		expected, ok := expectedHandicap[key]
		if !ok {
			expected = &entity.WinHandicap{}
		}
		assert.Equal(t, expected.Win1, handicap.Win1, caption+".Win1 "+key)
		assert.Equal(t, expected.Win2, handicap.Win2, caption+".Win2 "+key)
	}
}

func GetBetcenterMatch(t *testing.T, fileName string, matchID int64) entity.Game {

	body, err := getFile(fileName)
	if err != nil {
		t.Fatalf("[ERROR] Не удалось прочитать файл %s. Err: %s", fileName, err)
	}

	var apiResponse entity.RequestMatchData
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		t.Fatalf("[ERROR] Не удалось Unmarshal файл %s. Err: %s", fileName, err)
	}

	games := apiResponse.Games

	if len(games) == 0 {
		t.Fatalf("[ERROR] Файл не содержит матчей. File: %s", fileName)
	}

	game := games[0]
	if game.ID != matchID {
		t.Fatalf("[ERROR] Файл не содержит матча ID: %d. File: %s", matchID, fileName)
	}

	return game
}
