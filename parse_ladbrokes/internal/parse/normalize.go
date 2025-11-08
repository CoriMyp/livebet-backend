package parse

import (
	"regexp"
	"strings"
)

func normalizeFootballLeague(league string) string {
	return normalizeAllName(league)
}

func normalizeFootballTeam(team string) string {
	re := regexp.MustCompile(`\b(FC|SC|FK|CF|CD|NK|LK|U\d+)\b`) // отдельные слова: FC,SC,FK,CF,CD,NK,LK или U затем цифры
	team = re.ReplaceAllString(team, "")

	team = strings.ReplaceAll(team, " FC", "")

	return normalizeAllName(team)
}

func normalizeTennisLeague(league string) string {
	// In parse.go already normalized:
	// ATP / WTA - ATP Montpellier => ATP Montpellier
	return normalizeAllName(league)
}

func normalizeTennisTeam(team string) string {
	if strings.Contains(team, "/") {
		// парный матч
		return normalizeAllName(team)
	}

	// "Barkova, Tatiana" => "Tatiana Barkova"

	split := strings.Split(team, ", ")

	if len(split) == 2 {
		lastName := split[0]
		firstName := split[1] // имя игрока
		team = firstName + " " + lastName
	}

	return normalizeAllName(team)
}

func normalizeAllName(name string) string {
	// Удаляем запятые и дефисы
	name = strings.ReplaceAll(name, ",", "")
	name = strings.ReplaceAll(name, "-", "")

	// Удаляем двойные пробелы и пробелы в начале и конце
	name = strings.Join(strings.Fields(name), " ")

	// Переводим строку в нижний регистр
	name = strings.ToLower(name)

	return name
}
