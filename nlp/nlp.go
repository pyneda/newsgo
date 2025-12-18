package nlp

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var wordRegex = regexp.MustCompile(`\b\w+\b`)

func ExtractKeywords(text string, lang string, maxKeywords int) []string {
	if text == "" || maxKeywords <= 0 {
		return []string{}
	}

	text = normalizeText(text)
	words := wordRegex.FindAllString(text, -1)
	stopWords := GetStopWords(lang)

	wordFreq := make(map[string]int)
	for _, word := range words {
		word = strings.ToLower(word)
		if len(word) < 3 {
			continue
		}
		if stopWords[word] {
			continue
		}
		if !hasLetter(word) {
			continue
		}
		wordFreq[word]++
	}

	type wordCount struct {
		word  string
		count int
	}

	var sorted []wordCount
	for word, count := range wordFreq {
		sorted = append(sorted, wordCount{word, count})
	}

	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].count != sorted[j].count {
			return sorted[i].count > sorted[j].count
		}
		return sorted[i].word < sorted[j].word
	})

	var keywords []string
	for i, wc := range sorted {
		if i >= maxKeywords {
			break
		}
		keywords = append(keywords, wc.word)
	}

	return keywords
}

func ExtractKeywordsWithScores(text string, lang string, maxKeywords int) map[string]float64 {
	if text == "" || maxKeywords <= 0 {
		return map[string]float64{}
	}

	text = normalizeText(text)
	words := wordRegex.FindAllString(text, -1)
	stopWords := GetStopWords(lang)

	wordFreq := make(map[string]int)
	totalWords := 0

	for _, word := range words {
		word = strings.ToLower(word)
		if len(word) < 3 {
			continue
		}
		if stopWords[word] {
			continue
		}
		if !hasLetter(word) {
			continue
		}
		wordFreq[word]++
		totalWords++
	}

	if totalWords == 0 {
		return map[string]float64{}
	}

	type wordScore struct {
		word  string
		score float64
	}

	var sorted []wordScore
	for word, count := range wordFreq {
		score := (float64(count) * 1.5 / float64(totalWords)) + 1
		sorted = append(sorted, wordScore{word, score})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].score > sorted[j].score
	})

	result := make(map[string]float64)
	for i, ws := range sorted {
		if i >= maxKeywords {
			break
		}
		result[ws.word] = ws.score
	}

	return result
}

func DetectLanguage(text string) string {
	if text == "" {
		return "en"
	}

	charFreq := getCharFrequency(text)

	langProfiles := map[string]map[rune]bool{
		"en": {'e': true, 't': true, 'a': true, 'o': true, 'i': true, 'n': true, 's': true, 'h': true, 'r': true},
		"es": {'e': true, 'a': true, 'o': true, 's': true, 'n': true, 'r': true, 'i': true, 'd': true, 'l': true},
		"fr": {'e': true, 'a': true, 's': true, 'i': true, 'n': true, 't': true, 'r': true, 'u': true, 'l': true},
		"de": {'e': true, 'n': true, 'i': true, 's': true, 'r': true, 't': true, 'a': true, 'd': true, 'h': true},
		"it": {'e': true, 'a': true, 'i': true, 'o': true, 'n': true, 'l': true, 'r': true, 't': true, 's': true},
		"pt": {'a': true, 'e': true, 'o': true, 's': true, 'r': true, 'i': true, 'd': true, 'm': true, 'n': true},
		"ru": {'о': true, 'е': true, 'а': true, 'и': true, 'н': true, 'т': true, 'с': true, 'р': true, 'в': true},
		"zh": {'的': true, '一': true, '是': true, '不': true, '了': true, '在': true, '人': true, '有': true, '我': true},
		"ja": {'の': true, 'い': true, 'る': true, 'た': true, 'が': true, 'に': true, 'て': true, 'は': true, 'で': true},
		"ar": {'ا': true, 'ل': true, 'م': true, 'و': true, 'ن': true, 'ي': true, 'ر': true, 'ب': true, 'ت': true},
		"ko": {'이': true, '다': true, '은': true, '는': true, '가': true, '에': true, '을': true, '를': true, '의': true},
	}

	uniqueChars := map[string][]rune{
		"es": {'ñ', 'á', 'é', 'í', 'ó', 'ú'},
		"fr": {'ç', 'œ', 'æ', 'à', 'â', 'ê', 'î', 'ô', 'û', 'ë', 'ï', 'ü', 'ÿ'},
		"de": {'ä', 'ö', 'ü', 'ß'},
		"pt": {'ã', 'õ', 'ç'},
	}

	scores := make(map[string]int)

	for lang, chars := range uniqueChars {
		for _, char := range chars {
			if count, ok := charFreq[char]; ok && count > 0 {
				scores[lang] += count * 10
			}
		}
	}

	for lang, profile := range langProfiles {
		for char, count := range charFreq {
			if profile[char] {
				scores[lang] += count
			}
		}
	}

	bestLang := "en"
	bestScore := 0

	for lang, score := range scores {
		if score > bestScore {
			bestLang = lang
			bestScore = score
		}
	}

	return bestLang
}

func normalizeText(text string) string {
	text = strings.ToLower(text)
	text = strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) {
			return ' '
		}
		return r
	}, text)
	return strings.TrimSpace(text)
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func getCharFrequency(text string) map[rune]int {
	freq := make(map[rune]int)
	for _, char := range strings.ToLower(text) {
		if unicode.IsLetter(char) {
			freq[char]++
		}
	}
	return freq
}
