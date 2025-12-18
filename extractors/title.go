package extractors

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

var titleSuffixPatterns = []string{
	` - [^-]+$`,
	` \| [^|]+$`,
	` : [^:]+$`,
	` — [^—]+$`,
	` – [^–]+$`,
}

func ExtractTitle(doc *parsers.Document) string {
	candidates := []string{}

	if content := doc.GetMetaContentBySelector("meta[property='og:title']"); content != "" {
		candidates = append(candidates, content)
	}

	if content := doc.GetMetaContentBySelector("meta[name='twitter:title']"); content != "" {
		candidates = append(candidates, content)
	}

	if content := doc.GetMetaContentBySelector("meta[property='article:title']"); content != "" {
		candidates = append(candidates, content)
	}

	if title := strings.TrimSpace(doc.Find("title").Text()); title != "" {
		candidates = append(candidates, title)
	}

	doc.Find("h1").Each(func(_ int, s *goquery.Selection) {
		if text := strings.TrimSpace(s.Text()); text != "" && len(text) < 300 {
			candidates = append(candidates, text)
		}
	})

	if len(candidates) == 0 {
		return ""
	}

	for i, c := range candidates {
		candidates[i] = cleanTitle(c)
	}

	shortestLen := 10000
	shortestIdx := 0
	for i := 0; i < len(candidates) && i < 4; i++ {
		if len(candidates[i]) < shortestLen && len(candidates[i]) > 5 {
			shortestLen = len(candidates[i])
			shortestIdx = i
		}
	}

	if shortestLen < 10000 {
		return candidates[shortestIdx]
	}

	for _, c := range candidates {
		if c != "" {
			return c
		}
	}

	return ""
}

func cleanTitle(title string) string {
	title = strings.TrimSpace(title)

	for _, pattern := range titleSuffixPatterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(title); len(matches) > 0 {
			suffix := matches[0]
			if len(suffix) < 40 {
				title = strings.TrimSuffix(title, suffix)
				title = strings.TrimSpace(title)
				break
			}
		}
	}

	whitespaceRegex := regexp.MustCompile(`\s+`)
	title = whitespaceRegex.ReplaceAllString(title, " ")

	return strings.TrimSpace(title)
}
