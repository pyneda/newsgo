package urls

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	badExtensions = map[string]bool{
		".css": true, ".js": true, ".json": true, ".xml": true,
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".ico": true, ".webp": true,
		".mp3": true, ".mp4": true, ".avi": true, ".mov": true, ".wmv": true, ".flv": true, ".webm": true,
		".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true,
		".zip": true, ".rar": true, ".gz": true, ".tar": true, ".7z": true,
		".exe": true, ".dmg": true, ".apk": true, ".deb": true, ".rpm": true,
		".woff": true, ".woff2": true, ".ttf": true, ".eot": true, ".otf": true,
	}

	badPathPatterns = []string{
		"/tag/", "/tags/", "/category/", "/categories/",
		"/author/", "/authors/", "/search", "/feed",
		"/login", "/register", "/signup", "/signin",
		"/cart", "/checkout", "/account", "/profile",
		"/wp-admin", "/wp-content", "/wp-includes",
	}
)

func IsValid(rawURL string) bool {
	if rawURL == "" {
		return false
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}

	if parsed.Host == "" {
		return false
	}

	path := strings.ToLower(parsed.Path)

	for ext := range badExtensions {
		if strings.HasSuffix(path, ext) {
			return false
		}
	}

	for _, pattern := range badPathPatterns {
		if strings.Contains(path, pattern) {
			return false
		}
	}

	return true
}

func Prepare(rawURL string, baseURL string) string {
	if rawURL == "" {
		return ""
	}

	rawURL = strings.TrimSpace(rawURL)

	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	if !parsed.IsAbs() && baseURL != "" {
		base, err := url.Parse(baseURL)
		if err != nil {
			return ""
		}
		parsed = base.ResolveReference(parsed)
	}

	if parsed.Scheme == "" {
		parsed.Scheme = "https"
	}

	return parsed.String()
}

func GetDomain(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return parsed.Host
}

func GetScheme(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "https"
	}
	if parsed.Scheme == "" {
		return "https"
	}
	return parsed.Scheme
}

func ExtractDateFromURL(rawURL string) (year, month, day string) {
	patterns := []string{
		`/(\d{4})/(\d{2})/(\d{2})/`,
		`/(\d{4})/(\d{2})/(\d{2})(?:[/-]|$)`,
		`/(\d{4})-(\d{2})-(\d{2})/`,
		`/(\d{4})-(\d{2})-(\d{2})(?:[/-]|$)`,
		`(\d{4})(\d{2})(\d{2})`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(rawURL)
		if len(matches) == 4 {
			return matches[1], matches[2], matches[3]
		}
	}

	return "", "", ""
}

func StripQueryString(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	parsed.RawQuery = ""
	return parsed.String()
}

func StripFragment(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	parsed.Fragment = ""
	return parsed.String()
}

func Normalize(rawURL string) string {
	rawURL = StripFragment(rawURL)
	rawURL = strings.TrimSuffix(rawURL, "/")
	return rawURL
}
