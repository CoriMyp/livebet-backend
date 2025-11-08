package parse

import (
	"regexp"
	"strings"
)

func normalizeFootballLeague(league string) string {
	reg := regexp.MustCompile(`\(.*\)`)
	league = reg.ReplaceAllString(league, "")
	league = strings.ReplaceAll(league, "|", "")

	return normalizeAllName(league)
}

func normalizeFootballTeam(team string) string {
	reg := regexp.MustCompile(`\b(FK|FC|SC|AC|SK|CD|Esports)\b|\(.*\)`)
	team = reg.ReplaceAllString(team, "")

	return normalizeAllName(team)
}

func normalizeTennisLeague(league string) string {
	reg := regexp.MustCompile(`\b(Doubles|Qual.|Tennis|Series)\b|\(.*\)`)
	league = reg.ReplaceAllString(league, "")

	return normalizeAllName(league)
}

func normalizeTennisTeam(team string) string {
	if strings.Contains(team, "/") {
		teams := strings.Split(team, "/")
		for i, _ := range teams {
			teams[i] = normalizeTennisTeam(teams[i])
		}
		return strings.Join(teams, "/")
	}
	words := strings.Split(team, ", ")
	if len(words) == 2 {
		lastName := words[0]  // Фамилия
		firstName := words[1] // Имя
		team = firstName + " " + lastName
	}
	return normalizeAllName(team)
}

func normalizeBasketballLeague(league string) string {
	reg := regexp.MustCompile(`\(.*\)`)
	league = reg.ReplaceAllString(league, "")
	return normalizeAllName(league)
}

func normalizeBasketballTeam(team string) string {
	reg := regexp.MustCompile(`\b(BC|FC|CD|Esports)\b|\(.*\)`)
	team = reg.ReplaceAllString(team, "")
	return normalizeAllName(team)
}

func normalizeAllName(name string) string {
	// Удаляем запятые и дефисы
	name = strings.ReplaceAll(name, ",", "")
	name = strings.ReplaceAll(name, ".", "")
	name = strings.ReplaceAll(name, "-", "")

	// Удаляем двойные пробелы и пробелы в начале и конце
	name = strings.Join(strings.Fields(name), " ")

	// Переводим строку в нижний регистр
	name = strings.ToLower(name)

	return name
}
