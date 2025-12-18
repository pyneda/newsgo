package cleaners

import (
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	tabsRegex        = regexp.MustCompile(`\t+`)
	lineBreaksRegex  = regexp.MustCompile(`[\r\n]+`)
	spacesRegex      = regexp.MustCompile(`\s+`)
	scriptStyleRegex = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	commentRegex     = regexp.MustCompile(`(?s)<!--.*?-->`)
	tagRegex         = regexp.MustCompile(`<[^>]*>`)

	htmlEntities = map[string]string{
		"&nbsp;":   " ",
		"&lt;":     "<",
		"&gt;":     ">",
		"&amp;":    "&",
		"&quot;":   "\"",
		"&apos;":   "'",
		"&rsquo;":  "'",
		"&lsquo;":  "'",
		"&rdquo;":  `"`,
		"&ldquo;":  `"`,
		"&mdash;":  "—",
		"&ndash;":  "–",
		"&hellip;": "…",
	}
)

func CleanHTML(html string) string {
	html = scriptStyleRegex.ReplaceAllString(html, "")
	html = commentRegex.ReplaceAllString(html, "")
	html = spacesRegex.ReplaceAllString(html, " ")
	return strings.TrimSpace(html)
}

func SanitizeHTML(html string) string {
	policy := bluemonday.UGCPolicy()
	policy.AllowElements("p", "br", "hr", "h1", "h2", "h3", "h4", "h5", "h6",
		"ul", "ol", "li", "blockquote", "pre", "code", "figure", "figcaption")
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowAttrs("src", "alt", "title").OnElements("img")
	return policy.Sanitize(html)
}

func StripTags(html string) string {
	html = scriptStyleRegex.ReplaceAllString(html, "")
	html = tagRegex.ReplaceAllString(html, " ")
	return CleanText(html)
}

func CleanText(text string) string {
	if text == "" {
		return ""
	}
	text = ReplaceEntities(text)
	text = tabsRegex.ReplaceAllString(text, " ")
	text = lineBreaksRegex.ReplaceAllString(text, "\n")
	text = spacesRegex.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func ReplaceEntities(text string) string {
	for entity, char := range htmlEntities {
		text = strings.ReplaceAll(text, entity, char)
	}
	numericRegex := regexp.MustCompile(`&#(\d+);`)
	text = numericRegex.ReplaceAllStringFunc(text, func(match string) string {
		var code int
		numRe := regexp.MustCompile(`\d+`)
		n := numRe.FindString(match)
		if n != "" {
			for _, c := range n {
				code = code*10 + int(c-'0')
			}
			if code > 0 && code < 65536 {
				return string(rune(code))
			}
		}
		return match
	})
	return text
}

func NormalizeWhitespace(text string) string {
	text = spacesRegex.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func TruncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	truncated := text[:maxLen]
	if lastSpace := strings.LastIndex(truncated, " "); lastSpace > maxLen/2 {
		truncated = truncated[:lastSpace]
	}
	return truncated + "..."
}
