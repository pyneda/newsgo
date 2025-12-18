package extractors

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

func ExtractTopImage(doc *parsers.Document, baseURL string) string {
	if img := doc.GetMetaContentBySelector("meta[property='og:image']"); img != "" {
		return doc.AbsoluteURL(img)
	}

	if img := doc.GetMetaContentBySelector("meta[name='twitter:image']"); img != "" {
		return doc.AbsoluteURL(img)
	}

	if img := doc.GetMetaContentBySelector("meta[name='twitter:image:src']"); img != "" {
		return doc.AbsoluteURL(img)
	}

	doc.Find("[itemprop='image']").Each(func(_ int, s *goquery.Selection) {
		if src, exists := s.Attr("content"); exists && src != "" {
			return
		}
		if src, exists := s.Attr("src"); exists && src != "" {
			return
		}
	})

	var topImage string
	doc.Find("article img, .article img, .content img, .post img, .entry img").Each(func(_ int, s *goquery.Selection) {
		if topImage != "" {
			return
		}
		src := getImageSrc(s)
		if src != "" && isValidImageURL(src) {
			topImage = doc.AbsoluteURL(src)
		}
	})

	if topImage != "" {
		return topImage
	}

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		if topImage != "" {
			return
		}
		src := getImageSrc(s)
		if src != "" && isValidImageURL(src) {
			topImage = doc.AbsoluteURL(src)
		}
	})

	return topImage
}

func ExtractImages(doc *parsers.Document, baseURL string) []string {
	seen := make(map[string]bool)
	var images []string

	if topImg := ExtractTopImage(doc, baseURL); topImg != "" {
		seen[topImg] = true
		images = append(images, topImg)
	}

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		src := getImageSrc(s)
		if src == "" || !isValidImageURL(src) {
			return
		}

		absURL := doc.AbsoluteURL(src)
		if absURL != "" && !seen[absURL] {
			seen[absURL] = true
			images = append(images, absURL)
		}
	})

	return images
}

func getImageSrc(s *goquery.Selection) string {
	if src, exists := s.Attr("src"); exists && src != "" {
		return src
	}
	if src, exists := s.Attr("data-src"); exists && src != "" {
		return src
	}
	if src, exists := s.Attr("data-lazy-src"); exists && src != "" {
		return src
	}
	if src, exists := s.Attr("data-original"); exists && src != "" {
		return src
	}
	return ""
}

func isValidImageURL(src string) bool {
	if src == "" {
		return false
	}

	lower := strings.ToLower(src)

	if strings.HasPrefix(lower, "data:") {
		return false
	}

	invalidPatterns := []string{
		"spacer", "blank", "pixel", "tracking",
		"1x1", "advertisement", "banner", "sprite",
		"logo", "icon", "button", "badge",
	}

	for _, pattern := range invalidPatterns {
		if strings.Contains(lower, pattern) {
			return false
		}
	}

	return true
}
