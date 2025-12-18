package urls

import (
	"testing"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://example.com/article/news-story", true},
		{"http://example.com/2024/01/15/breaking-news", true},
		{"https://example.com", true},
		{"", false},
		{"not-a-url", false},
		{"ftp://example.com/file", false},
		{"https://example.com/image.png", false},
		{"https://example.com/style.css", false},
		{"https://example.com/script.js", false},
		{"https://example.com/file.pdf", false},
		{"https://example.com/tag/politics", false},
		{"https://example.com/category/news", false},
		{"https://example.com/author/john", false},
		{"https://example.com/search?q=test", false},
		{"https://example.com/login", false},
		{"https://example.com/wp-admin/post.php", false},
	}

	for _, tt := range tests {
		got := IsValid(tt.url)
		if got != tt.want {
			t.Errorf("IsValid(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestPrepare(t *testing.T) {
	tests := []struct {
		url     string
		baseURL string
		want    string
	}{
		{"/article/news", "https://example.com", "https://example.com/article/news"},
		{"//cdn.example.com/image.jpg", "", "https://cdn.example.com/image.jpg"},
		{"https://example.com/page", "", "https://example.com/page"},
		{"article/news", "https://example.com/section/", "https://example.com/section/article/news"},
		{"", "https://example.com", ""},
		{"   https://example.com/page   ", "", "https://example.com/page"},
	}

	for _, tt := range tests {
		got := Prepare(tt.url, tt.baseURL)
		if got != tt.want {
			t.Errorf("Prepare(%q, %q) = %q, want %q", tt.url, tt.baseURL, got, tt.want)
		}
	}
}

func TestGetDomain(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com/article", "example.com"},
		{"https://www.example.com/page", "www.example.com"},
		{"https://sub.domain.example.com/", "sub.domain.example.com"},
		{"invalid", ""},
	}

	for _, tt := range tests {
		got := GetDomain(tt.url)
		if got != tt.want {
			t.Errorf("GetDomain(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestGetScheme(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com", "https"},
		{"http://example.com", "http"},
		{"example.com", "https"},
		{"", "https"},
	}

	for _, tt := range tests {
		got := GetScheme(tt.url)
		if got != tt.want {
			t.Errorf("GetScheme(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestExtractDateFromURL(t *testing.T) {
	tests := []struct {
		url               string
		wantYear, wantMonth, wantDay string
	}{
		{"https://example.com/2024/01/15/article", "2024", "01", "15"},
		{"https://example.com/news/2023-12-25-story", "2023", "12", "25"},
		{"https://example.com/article", "", "", ""},
	}

	for _, tt := range tests {
		year, month, day := ExtractDateFromURL(tt.url)
		if year != tt.wantYear || month != tt.wantMonth || day != tt.wantDay {
			t.Errorf("ExtractDateFromURL(%q) = (%q, %q, %q), want (%q, %q, %q)",
				tt.url, year, month, day, tt.wantYear, tt.wantMonth, tt.wantDay)
		}
	}
}

func TestStripQueryString(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com/page?foo=bar", "https://example.com/page"},
		{"https://example.com/page?foo=bar&baz=qux", "https://example.com/page"},
		{"https://example.com/page", "https://example.com/page"},
	}

	for _, tt := range tests {
		got := StripQueryString(tt.url)
		if got != tt.want {
			t.Errorf("StripQueryString(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestStripFragment(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com/page#section", "https://example.com/page"},
		{"https://example.com/page#", "https://example.com/page"},
		{"https://example.com/page", "https://example.com/page"},
	}

	for _, tt := range tests {
		got := StripFragment(tt.url)
		if got != tt.want {
			t.Errorf("StripFragment(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com/page/", "https://example.com/page"},
		{"https://example.com/page#section", "https://example.com/page"},
		{"https://example.com/page/#section", "https://example.com/page"},
	}

	for _, tt := range tests {
		got := Normalize(tt.url)
		if got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}
