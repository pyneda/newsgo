package extractors

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/parsers"
)

var videoHostPatterns = []string{
	"youtube.com", "youtu.be",
	"vimeo.com",
	"dailymotion.com",
	"twitch.tv",
	"facebook.com/video",
	"twitter.com/i/videos",
}

func ExtractVideos(doc *parsers.Document, baseURL string) []string {
	seen := make(map[string]bool)
	var videos []string

	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		jsonText := s.Text()
		re := regexp.MustCompile(`"(?:videoUrl|contentUrl|embedUrl)"\s*:\s*"([^"]+)"`)
		matches := re.FindAllStringSubmatch(jsonText, -1)
		for _, match := range matches {
			if len(match) > 1 {
				url := match[1]
				if !seen[url] {
					seen[url] = true
					videos = append(videos, url)
				}
			}
		}
	})

	doc.Find("iframe[src]").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists || src == "" {
			return
		}
		if isVideoURL(src) && !seen[src] {
			seen[src] = true
			videos = append(videos, doc.AbsoluteURL(src))
		}
	})

	doc.Find("video source[src], video[src]").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists || src == "" {
			return
		}
		absURL := doc.AbsoluteURL(src)
		if !seen[absURL] {
			seen[absURL] = true
			videos = append(videos, absURL)
		}
	})

	doc.Find("embed[src], object param[name='movie']").Each(func(_ int, s *goquery.Selection) {
		var src string
		if s.Is("embed") {
			src, _ = s.Attr("src")
		} else {
			src, _ = s.Attr("value")
		}
		if src != "" && isVideoURL(src) && !seen[src] {
			seen[src] = true
			videos = append(videos, doc.AbsoluteURL(src))
		}
	})

	return videos
}

func isVideoURL(url string) bool {
	lower := strings.ToLower(url)

	for _, pattern := range videoHostPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	videoExtensions := []string{".mp4", ".webm", ".ogg", ".ogv", ".avi", ".mov", ".flv"}
	for _, ext := range videoExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}

	return false
}
