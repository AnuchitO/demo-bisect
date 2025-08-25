package main

var forbiddenWords = []string{
	"spam",
	"advertisement",
	"viagra",
	" cialis",
	"xanax",
	"oxycontin",
	"heroin",
	"cocaine",
	"fentanyl",
	"morphine",
	"ketamine",
	"ecstasy",
	" LSD",
	"MDMA",
}

func isForbiddenWord(word string) bool {
	for _, w := range forbiddenWords {
		if w == word {
			return true
		}
	}
	return false
}
