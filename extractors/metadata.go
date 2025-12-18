package extractors

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

func ExtractLanguage(doc *parsers.Document) string {
	if lang, exists := doc.Find("html").Attr("lang"); exists && lang != "" {
		return normalizeLanguage(lang)
	}

	if lang := doc.GetMetaContent("language"); lang != "" {
		return normalizeLanguage(lang)
	}

	if lang := doc.GetMetaContentBySelector("meta[property='og:locale']"); lang != "" {
		return normalizeLanguage(lang)
	}

	if lang := doc.GetMetaContent("content-language"); lang != "" {
		return normalizeLanguage(lang)
	}

	return ""
}

func ExtractDescription(doc *parsers.Document) string {
	if desc := doc.GetMetaContent("description"); desc != "" {
		return desc
	}

	if desc := doc.GetMetaContentBySelector("meta[property='og:description']"); desc != "" {
		return desc
	}

	if desc := doc.GetMetaContentBySelector("meta[name='twitter:description']"); desc != "" {
		return desc
	}

	return ""
}

func ExtractMetaKeywords(doc *parsers.Document) []string {
	content := doc.GetMetaContent("keywords")
	if content == "" {
		content = doc.GetMetaContent("news_keywords")
	}
	if content == "" {
		return []string{}
	}

	var keywords []string
	for _, kw := range strings.Split(content, ",") {
		kw = strings.TrimSpace(kw)
		if kw != "" {
			keywords = append(keywords, kw)
		}
	}

	return keywords
}

func ExtractCanonical(doc *parsers.Document, baseURL string) string {
	var canonical string

	doc.Find("link[rel='canonical']").Each(func(_ int, s *goquery.Selection) {
		if canonical == "" {
			canonical, _ = s.Attr("href")
		}
	})

	if canonical == "" {
		canonical = doc.GetMetaContentBySelector("meta[property='og:url']")
	}

	if canonical != "" {
		return doc.AbsoluteURL(canonical)
	}

	return baseURL
}

func ExtractSiteName(doc *parsers.Document) string {
	if name := doc.GetMetaContentBySelector("meta[property='og:site_name']"); name != "" {
		return name
	}

	if name := doc.GetMetaContent("application-name"); name != "" {
		return name
	}

	return ""
}

func ExtractFavicon(doc *parsers.Document, baseURL string) string {
	selectors := []string{
		"link[rel='icon']",
		"link[rel='shortcut icon']",
		"link[rel='apple-touch-icon']",
	}

	for _, sel := range selectors {
		var href string
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if href == "" {
				href, _ = s.Attr("href")
			}
		})
		if href != "" {
			return doc.AbsoluteURL(href)
		}
	}

	return ""
}

func normalizeLanguage(lang string) string {
	lang = strings.TrimSpace(lang)
	lang = strings.ToLower(lang)

	if idx := strings.Index(lang, "_"); idx > 0 {
		lang = lang[:idx]
	}
	if idx := strings.Index(lang, "-"); idx > 0 {
		lang = lang[:idx]
	}

	return lang
}
