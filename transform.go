package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func applyHex(text string) string {
	re := regexp.MustCompile(`([0-9a-fA-F]+)\s+\(hex\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		num, err := strconv.ParseInt(parts[1], 16, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", num)
	})
}

func applyBin(text string) string {
	re := regexp.MustCompile(`([0-1]+)\s+\(bin\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		num, err := strconv.ParseInt(parts[1], 2, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", num)
	})
}

func applyCases(text string) string {
	tagRe := regexp.MustCompile(`(?i)\((up|low|cap),?\s*(\d+)?\)`)
	wordRe := regexp.MustCompile(`\b\w+\b`)

	for {
		loc := tagRe.FindStringSubmatchIndex(text)
		if loc == nil {
			break
		}

		action := strings.ToLower(text[loc[2]:loc[3]])

		count := 1
		if loc[4] != -1 {
			count, _ = strconv.Atoi(text[loc[4]:loc[5]])
		}

		before := strings.TrimRight(text[:loc[0]], " ")
		after := text[loc[1]:]

		words := wordRe.FindAllStringIndex(before, -1)

		if len(words) == 0 {
			text = before + after
			continue
		}

		start := len(words) - count
		if start < 0 {
			start = 0
		}

		b := []byte(before)

		for i := start; i < len(words); i++ {
			wStart := words[i][0]
			wEnd := words[i][1]

			word := before[wStart:wEnd]

			switch action {
			case "up":
				word = strings.ToUpper(word)
			case "low":
				word = strings.ToLower(word)
			case "cap":
				word = capitalize(word)
			}

			copy(b[wStart:wEnd], word)
		}

		text = string(b) + after
	}

	return text
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func applyArticle(text string) string {

	re1 := regexp.MustCompile(`(?i)\b(a)\b(\s+)([aeiouAEIOUhH]\w*)`)
	text = re1.ReplaceAllStringFunc(text, func(match string) string {
		parts := re1.FindStringSubmatch(match)
		article := parts[1]
		space := parts[2]
		nextWord := parts[3]

		if article == "A" {
			return "An" + space + nextWord
		}
		return "an" + space + nextWord
	})

	re2 := regexp.MustCompile(`(?i)\b(an)\b(\s+)([^aeiouAEIOUhH\s]\w*)`)
	text = re2.ReplaceAllStringFunc(text, func(match string) string {
		parts := re2.FindStringSubmatch(match)
		article := parts[1]
		space := parts[2]
		nextWord := parts[3]

		if article == "AN" {
			return "A" + space + nextWord
		}
		return "a" + space + nextWord
	})

	return text
}

func applyPunctuation(text string) string {

	re1 := regexp.MustCompile(`\s+([.,!?:;]+)`)
	text = re1.ReplaceAllString(text, "$1")

	re2 := regexp.MustCompile(`([.,!?:;]+)(\s*)(\w)`)
	text = re2.ReplaceAllString(text, "$1 $3")

	return text
}

func applyQuotes(text string) string {
	re := regexp.MustCompile(`'\s+(.+?)\s+'`)
	return re.ReplaceAllString(text, "'$1'")
}

func transform(text string) string {
	text = applyHex(text)
	text = applyBin(text)
	text = applyCases(text)
	text = applyArticle(text)
	text = applyPunctuation(text)
	text = applyQuotes(text)
	return text
}
