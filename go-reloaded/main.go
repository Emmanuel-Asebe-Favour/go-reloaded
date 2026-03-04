package main

import (
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		return
	}

	text := string(content)

	// Preserve newlines
	lines := strings.Split(text, "\n")
	var processedLines []string

	for _, line := range lines {
		words := strings.Fields(line)

		words = processHexBin(words)
		words = processCaseCommands(words)

		lineResult := strings.Join(words, " ")
		lineResult = fixPunctuation(lineResult)
		lineResult = fixQuotes(lineResult)
		lineResult = fixAAn(lineResult)

		processedLines = append(processedLines, lineResult)
	}

	result := strings.Join(processedLines, "\n")

	os.WriteFile(outputFile, []byte(result), 0644)
}

// ///////////////////////////////////////////////
// HEX & BIN
// ///////////////////////////////////////////////
func processHexBin(words []string) []string {
	result := []string{}
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && len(result) > 0 {
			num, err := strconv.ParseInt(result[len(result)-1], 16, 64)
			if err == nil {
				result[len(result)-1] = strconv.FormatInt(num, 10)
			}
			continue
		}
		if words[i] == "(bin)" && len(result) > 0 {
			num, err := strconv.ParseInt(result[len(result)-1], 2, 64)
			if err == nil {
				result[len(result)-1] = strconv.FormatInt(num, 10)
			}
			continue
		}
		result = append(result, words[i])
	}
	return result
}

// ///////////////////////////////////////////////
// CASE COMMANDS
// ///////////////////////////////////////////////
func processCaseCommands(words []string) []string {
	result := []string{}
	for i := 0; i < len(words); i++ {
		word := words[i]

		// Strip punctuation from command token
		cmd, punct := cleanCommand(word)

		// Simple commands
		switch cmd {
		case "(up)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToUpper(result[len(result)-1])
			}
			if punct != "" && len(result) > 0 {
				result[len(result)-1] += punct
			}
			continue
		case "(low)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToLower(result[len(result)-1])
			}
			if punct != "" && len(result) > 0 {
				result[len(result)-1] += punct
			}
			continue
		case "(cap)":
			if len(result) > 0 {
				result[len(result)-1] = capitalize(result[len(result)-1])
			}
			if punct != "" && len(result) > 0 {
				result[len(result)-1] += punct
			}
			continue
		}

		// Advanced commands like "(up," "2)" or "(up," "2)."
		if (cmd == "(up," || cmd == "(low," || cmd == "(cap,") && i+1 < len(words) {
			numPart := strings.TrimSuffix(words[i+1], ")")
			num, err := strconv.Atoi(numPart)
			if err != nil {
				num = 1
			}
			for j := 0; j < num && len(result)-1-j >= 0; j++ {
				index := len(result) - 1 - j
				switch cmd {
				case "(up,":
					result[index] = strings.ToUpper(result[index])
				case "(low,":
					result[index] = strings.ToLower(result[index])
				case "(cap,":
					result[index] = capitalize(result[index])
				}
			}
			if punct != "" && len(result) > 0 {
				result[len(result)-1] += punct
			}
			i++ // skip number token
			continue
		}

		// Normal word
		result = append(result, word)
	}

	return result
}

// Remove trailing punctuation from a command token
func cleanCommand(word string) (string, string) {
	trailing := ""
	for len(word) > 0 && strings.ContainsAny(string(word[len(word)-1]), ".,!?;:") {
		trailing = string(word[len(word)-1]) + trailing
		word = word[:len(word)-1]
	}
	return word, trailing
}

func capitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}

// ///////////////////////////////////////////////
// PUNCTUATION
// ///////////////////////////////////////////////
func fixPunctuation(text string) string {
	punct := []string{".", ",", "!", "?", ":", ";"}
	for _, p := range punct {
		text = strings.ReplaceAll(text, " "+p, p)
	}
	return text
}

// ///////////////////////////////////////////////
// QUOTES
// ///////////////////////////////////////////////
func fixQuotes(text string) string {
	var result []rune
	inQuote := false

	for i, r := range text {
		if r == '\'' {
			if inQuote {
				inQuote = false
			} else {
				inQuote = true
			}
			result = append(result, r)
			if !inQuote && i+1 < len(text) && text[i+1] != ' ' {
				result = append(result, ' ')
			}
			continue
		}

		if inQuote && r == ' ' {
			continue
		}

		result = append(result, r)
	}

	return strings.TrimSpace(string(result))
}

// ///////////////////////////////////////////////
// A → AN
// ///////////////////////////////////////////////
func fixAAn(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			firstLetter := rune(words[i+1][0])
			if isVowel(firstLetter) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return strings.Join(words, " ")
}

func isVowel(r rune) bool {
	r = unicode.ToLower(r)
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'h'
}
