package extractors

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

var dateFormats = []string{
	time.RFC3339,
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05-07:00",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"January 2, 2006",
	"Jan 2, 2006",
	"2 January 2006",
	"2 Jan 2006",
	"01/02/2006",
	"02/01/2006",
	"2006/01/02",
}

var monthNames = map[string]time.Month{
	"january": time.January, "february": time.February, "march": time.March,
	"april": time.April, "may": time.May, "june": time.June,
	"july": time.July, "august": time.August, "september": time.September,
	"october": time.October, "november": time.November, "december": time.December,
}

func ExtractPublishDate(doc *parsers.Document, baseURL string) time.Time {
	if date := extractDateFromSchema(doc); !date.IsZero() {
		return date
	}

	if date := extractDateFromMeta(doc); !date.IsZero() {
		return date
	}

	if date := extractDateFromSelectors(doc); !date.IsZero() {
		return date
	}

	if date := extractDateFromURL(baseURL); !date.IsZero() {
		return date
	}

	return time.Time{}
}

func extractDateFromSchema(doc *parsers.Document) time.Time {
	var result time.Time

	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		if !result.IsZero() {
			return
		}
		jsonText := s.Text()
		re := regexp.MustCompile(`"(datePublished|dateCreated)"\s*:\s*"([^"]+)"`)
		matches := re.FindStringSubmatch(jsonText)
		if len(matches) > 2 {
			result = parseDate(matches[2])
		}
	})

	if !result.IsZero() {
		return result
	}

	for _, prop := range []string{"datePublished", "dateCreated"} {
		doc.Find("[itemprop='" + prop + "']").Each(func(_ int, s *goquery.Selection) {
			if !result.IsZero() {
				return
			}
			if dt, exists := s.Attr("datetime"); exists && dt != "" {
				result = parseDate(dt)
			}
			if result.IsZero() {
				if dt, exists := s.Attr("content"); exists && dt != "" {
					result = parseDate(dt)
				}
			}
			if result.IsZero() {
				result = parseDate(strings.TrimSpace(s.Text()))
			}
		})
	}

	return result
}

func extractDateFromMeta(doc *parsers.Document) time.Time {
	selectors := []string{
		"meta[property='article:published_time']",
		"meta[property='og:published_time']",
		"meta[name='publish-date']",
		"meta[name='date']",
		"meta[name='DC.date.issued']",
		"meta[itemprop='datePublished']",
	}

	for _, sel := range selectors {
		var content string
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if content == "" {
				content, _ = s.Attr("content")
			}
		})
		if content != "" {
			if date := parseDate(content); !date.IsZero() {
				return date
			}
		}
	}

	return time.Time{}
}

func extractDateFromSelectors(doc *parsers.Document) time.Time {
	selectors := []string{
		"time[datetime]",
		"time",
		".date",
		".published",
		".article-date",
		".entry-date",
		".post-date",
	}

	for _, sel := range selectors {
		var result time.Time
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if !result.IsZero() {
				return
			}
			if s.Find("*").Length() > 3 {
				return
			}
			if dt, exists := s.Attr("datetime"); exists && dt != "" {
				result = parseDate(dt)
			}
			if result.IsZero() {
				text := strings.TrimSpace(s.Text())
				if text != "" && len(text) < 100 {
					result = parseDate(text)
				}
			}
		})
		if !result.IsZero() {
			return result
		}
	}

	return time.Time{}
}

func extractDateFromURL(rawURL string) time.Time {
	patterns := []string{
		`/(\d{4})/(\d{2})/(\d{2})/`,
		`/(\d{4})-(\d{2})-(\d{2})/`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(rawURL)
		if len(matches) == 4 {
			year, _ := strconv.Atoi(matches[1])
			month, _ := strconv.Atoi(matches[2])
			day, _ := strconv.Atoi(matches[3])
			if year >= 1990 && year <= time.Now().Year()+1 && month >= 1 && month <= 12 && day >= 1 && day <= 31 {
				return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
			}
		}
	}

	return time.Time{}
}

func parseDate(dateStr string) time.Time {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return time.Time{}
	}

	for _, format := range dateFormats {
		if date, err := time.Parse(format, dateStr); err == nil {
			if isValidDate(date) {
				return date
			}
		}
	}

	return parseDateFlexible(dateStr)
}

func parseDateFlexible(dateStr string) time.Time {
	var year, day int
	var month time.Month

	lower := strings.ToLower(dateStr)
	for name, m := range monthNames {
		if strings.Contains(lower, name) {
			month = m
			break
		}
	}

	yearRe := regexp.MustCompile(`\b(19|20)\d{2}\b`)
	if yearMatch := yearRe.FindString(dateStr); yearMatch != "" {
		year, _ = strconv.Atoi(yearMatch)
	}

	dayRe := regexp.MustCompile(`\b(\d{1,2})(st|nd|rd|th)?\b`)
	if dayMatch := dayRe.FindStringSubmatch(dateStr); len(dayMatch) > 1 {
		day, _ = strconv.Atoi(dayMatch[1])
		if day < 1 || day > 31 {
			day = 0
		}
	}

	if year > 0 && month > 0 && day > 0 {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		if isValidDate(date) {
			return date
		}
	}

	return time.Time{}
}

func isValidDate(date time.Time) bool {
	now := time.Now()
	if date.After(now.AddDate(0, 1, 0)) {
		return false
	}
	if date.Year() < 1990 {
		return false
	}
	return true
}
