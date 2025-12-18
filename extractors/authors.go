package extractors

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

var authorPrefixes = []string{
	"By ", "by ", "BY ", "Author: ", "Written by: ",
	"Reporter: ", "Editor: ", "Reported by: ", "Por ",
}

func ExtractAuthors(doc *parsers.Document, maxAuthors int) []string {
	if maxAuthors <= 0 {
		maxAuthors = 10
	}

	if authors := extractAuthorsFromSchema(doc); len(authors) > 0 {
		return cleanAuthors(authors, maxAuthors)
	}

	if authors := extractAuthorsFromMeta(doc); len(authors) > 0 {
		return cleanAuthors(authors, maxAuthors)
	}

	if authors := extractAuthorsFromSelectors(doc); len(authors) > 0 {
		return cleanAuthors(authors, maxAuthors)
	}

	if authors := extractAuthorsWithRegex(doc); len(authors) > 0 {
		return cleanAuthors(authors, maxAuthors)
	}

	return []string{}
}

func extractAuthorsFromSchema(doc *parsers.Document) []string {
	var authors []string

	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		jsonText := s.Text()
		re := regexp.MustCompile(`"author"[^}]*"name"\s*:\s*"([^"]+)"`)
		matches := re.FindAllStringSubmatch(jsonText, -1)
		for _, match := range matches {
			if len(match) > 1 {
				authors = append(authors, match[1])
			}
		}
	})

	doc.Find("[itemprop='author']").Each(func(_ int, s *goquery.Selection) {
		if name := s.Find("[itemprop='name']"); name.Length() > 0 {
			if text := strings.TrimSpace(name.Text()); text != "" && len(text) < 100 {
				authors = append(authors, text)
			}
		} else if text := strings.TrimSpace(s.Text()); text != "" && len(text) < 100 {
			authors = append(authors, text)
		}
	})

	return authors
}

func extractAuthorsFromMeta(doc *parsers.Document) []string {
	var authors []string

	selectors := []string{
		"meta[name='author']",
		"meta[name='article:author']",
		"meta[name='dc.creator']",
		"meta[property='article:author']",
	}

	for _, sel := range selectors {
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if content, exists := s.Attr("content"); exists && content != "" {
				if !isURL(content) {
					authors = append(authors, content)
				}
			}
		})
	}

	return authors
}

func extractAuthorsFromSelectors(doc *parsers.Document) []string {
	var authors []string

	selectors := []string{
		".author", ".byline", ".by-line", ".article-author",
		".story-author", ".meta-author", ".entry-author",
		"[class*='author-name']", "[class*='byline']",
		".writer", ".credits", ".credit",
	}

	for _, sel := range selectors {
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if s.Find("*").Length() > 5 {
				return
			}
			if text := strings.TrimSpace(s.Text()); text != "" && len(text) < 100 {
				authors = append(authors, text)
			}
		})
		if len(authors) > 0 {
			break
		}
	}

	return authors
}

func extractAuthorsWithRegex(doc *parsers.Document) []string {
	var authors []string

	text := doc.Text()
	if len(text) > 2000 {
		text = text[:2000]
	}

	patterns := []string{
		`(?i)By[:\s]+([A-Z][a-z]+\s+[A-Z][a-z]+)`,
		`(?i)Author[:\s]+([A-Z][a-z]+\s+[A-Z][a-z]+)`,
		`(?i)Written by[:\s]+([A-Z][a-z]+\s+[A-Z][a-z]+)`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllStringSubmatch(text, -1)
		for _, match := range matches {
			if len(match) > 1 {
				authors = append(authors, match[1])
			}
		}
		if len(authors) > 0 {
			break
		}
	}

	return authors
}

func cleanAuthors(authors []string, maxAuthors int) []string {
	seen := make(map[string]bool)
	var unique []string

	for _, author := range authors {
		author = cleanAuthorText(author)
		if len(author) < 2 || len(author) > 100 {
			continue
		}
		lower := strings.ToLower(author)
		if !seen[lower] {
			seen[lower] = true
			unique = append(unique, author)
		}
	}

	if len(unique) > maxAuthors {
		unique = unique[:maxAuthors]
	}

	return unique
}

func cleanAuthorText(author string) string {
	author = strings.TrimSpace(author)

	for _, prefix := range authorPrefixes {
		if strings.HasPrefix(author, prefix) {
			author = strings.TrimSpace(author[len(prefix):])
		}
	}

	spaceRegex := regexp.MustCompile(`\s+`)
	author = spaceRegex.ReplaceAllString(author, " ")

	return strings.TrimSpace(author)
}

func isURL(text string) bool {
	return strings.HasPrefix(text, "http://") ||
		strings.HasPrefix(text, "https://") ||
		strings.HasPrefix(text, "www.")
}
