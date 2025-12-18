package extractors

import (
	"strings"
	"testing"
	"time"

	"github.com/pyneda/newsgo/parsers"
)

const fullArticleHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Breaking News: Major Scientific Discovery - Science Daily</title>
    <meta property="og:title" content="Breaking News: Major Scientific Discovery">
    <meta property="og:description" content="Scientists announce groundbreaking findings.">
    <meta property="og:image" content="https://example.com/images/discovery.jpg">
    <meta property="og:url" content="https://example.com/news/discovery">
    <meta property="og:site_name" content="Science Daily">
    <meta name="author" content="Dr. Jane Smith">
    <meta name="keywords" content="science, discovery, research, breakthrough">
    <meta property="article:published_time" content="2024-03-15T14:30:00Z">
    <link rel="canonical" href="https://example.com/news/discovery">
    <link rel="icon" href="/favicon.ico">
    <script type="application/ld+json">
    {
        "@type": "NewsArticle",
        "headline": "Major Scientific Discovery",
        "author": {"@type": "Person", "name": "Dr. Jane Smith"},
        "datePublished": "2024-03-15T14:30:00Z"
    }
    </script>
</head>
<body>
    <header>
        <nav>Navigation menu</nav>
    </header>
    <article itemscope itemtype="http://schema.org/NewsArticle">
        <h1 itemprop="headline">Breaking News: Major Scientific Discovery</h1>
        <div class="byline">
            <span itemprop="author">Dr. Jane Smith</span>
            <time itemprop="datePublished" datetime="2024-03-15">March 15, 2024</time>
        </div>
        <div class="article-body" itemprop="articleBody">
            <p>Scientists at the International Research Institute have announced a groundbreaking discovery that could revolutionize our understanding of quantum physics.</p>
            <p>The research team, led by Dr. Jane Smith, spent five years conducting experiments and analyzing data before making this announcement.</p>
            <p>"This is one of the most significant findings in our field in decades," said Dr. Smith during a press conference. "The implications are far-reaching."</p>
            <p>The discovery challenges several long-held assumptions about particle behavior at the quantum level. Experts around the world are now reviewing the findings.</p>
            <p>According to preliminary analysis, the new findings could lead to advances in computing, medicine, and energy production.</p>
        </div>
        <img src="/images/lab.jpg" alt="Research laboratory">
        <iframe src="https://youtube.com/embed/abc123" width="560" height="315"></iframe>
    </article>
    <footer>
        <p>Copyright 2024</p>
    </footer>
</body>
</html>
`

func newTestDoc(html string) *parsers.Document {
	doc, _ := parsers.NewDocument(html, "https://example.com/news/article")
	return doc
}

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "extracts from og:title",
			html: `<html><head><meta property="og:title" content="OG Title"><title>Page Title - Site</title></head></html>`,
			want: "OG Title",
		},
		{
			name: "extracts from title tag when no og:title",
			html: `<html><head><title>Page Title</title></head></html>`,
			want: "Page Title",
		},
		{
			name: "removes site name suffix",
			html: `<html><head><title>Article Title - News Site</title></head></html>`,
			want: "Article Title",
		},
		{
			name: "extracts from h1 when no meta",
			html: `<html><body><h1>H1 Title</h1></body></html>`,
			want: "H1 Title",
		},
		{
			name: "full article",
			html: fullArticleHTML,
			want: "Breaking News: Major Scientific Discovery",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := newTestDoc(tt.html)
			got := ExtractTitle(doc)
			if got != tt.want {
				t.Errorf("ExtractTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractAuthors(t *testing.T) {
	tests := []struct {
		name    string
		html    string
		wantLen int
		wantFirst string
	}{
		{
			name:      "extracts from meta author",
			html:      `<html><head><meta name="author" content="John Doe"></head></html>`,
			wantLen:   1,
			wantFirst: "John Doe",
		},
		{
			name:      "extracts from schema.org",
			html:      `<html><body><span itemprop="author"><span itemprop="name">Jane Smith</span></span></body></html>`,
			wantLen:   1,
			wantFirst: "Jane Smith",
		},
		{
			name:      "extracts from byline class",
			html:      `<html><body><div class="byline">By Sarah Johnson</div></body></html>`,
			wantLen:   1,
			wantFirst: "Sarah Johnson",
		},
		{
			name:      "full article",
			html:      fullArticleHTML,
			wantLen:   1,
			wantFirst: "Dr. Jane Smith",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := newTestDoc(tt.html)
			got := ExtractAuthors(doc, 10)
			if len(got) < tt.wantLen {
				t.Errorf("ExtractAuthors() returned %d authors, want at least %d", len(got), tt.wantLen)
				return
			}
			if len(got) > 0 && got[0] != tt.wantFirst {
				t.Errorf("ExtractAuthors()[0] = %q, want %q", got[0], tt.wantFirst)
			}
		})
	}
}

func TestExtractPublishDate(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		baseURL  string
		wantYear int
	}{
		{
			name:     "extracts from article:published_time",
			html:     `<html><head><meta property="article:published_time" content="2024-03-15T14:30:00Z"></head></html>`,
			baseURL:  "",
			wantYear: 2024,
		},
		{
			name:     "extracts from time element",
			html:     `<html><body><time datetime="2023-12-25">December 25, 2023</time></body></html>`,
			baseURL:  "",
			wantYear: 2023,
		},
		{
			name:     "extracts from URL",
			html:     `<html><body></body></html>`,
			baseURL:  "https://example.com/2022/06/15/article",
			wantYear: 2022,
		},
		{
			name:     "extracts from schema.org",
			html:     `<html><body><span itemprop="datePublished" datetime="2021-01-01">Jan 1, 2021</span></body></html>`,
			baseURL:  "",
			wantYear: 2021,
		},
		{
			name:     "full article",
			html:     fullArticleHTML,
			baseURL:  "https://example.com/news/article",
			wantYear: 2024,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, _ := parsers.NewDocument(tt.html, tt.baseURL)
			got := ExtractPublishDate(doc, tt.baseURL)
			if got.IsZero() {
				t.Error("ExtractPublishDate() returned zero time")
				return
			}
			if got.Year() != tt.wantYear {
				t.Errorf("ExtractPublishDate().Year() = %d, want %d", got.Year(), tt.wantYear)
			}
		})
	}
}

func TestExtractBody(t *testing.T) {
	tests := []struct {
		name        string
		html        string
		wantContain string
	}{
		{
			name:        "extracts from article body",
			html:        fullArticleHTML,
			wantContain: "groundbreaking discovery",
		},
		{
			name: "extracts from itemprop articleBody",
			html: `<html><body><div itemprop="articleBody"><p>Main content here.</p></div></body></html>`,
			wantContain: "Main content",
		},
		{
			name: "extracts from article tag",
			html: `<html><body><article><p>Article paragraph one.</p><p>Article paragraph two.</p><p>Article paragraph three.</p></article></body></html>`,
			wantContain: "Article paragraph",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := newTestDoc(tt.html)
			got := ExtractBody(doc, "en")
			if !strings.Contains(got, tt.wantContain) {
				t.Errorf("ExtractBody() = %q, should contain %q", got, tt.wantContain)
			}
		})
	}
}

func TestExtractLanguage(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "extracts from html lang",
			html: `<html lang="en"><body></body></html>`,
			want: "en",
		},
		{
			name: "extracts from html lang with region",
			html: `<html lang="en-US"><body></body></html>`,
			want: "en",
		},
		{
			name: "extracts from og:locale",
			html: `<html><head><meta property="og:locale" content="es_ES"></head></html>`,
			want: "es",
		},
		{
			name: "full article",
			html: fullArticleHTML,
			want: "en",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := newTestDoc(tt.html)
			got := ExtractLanguage(doc)
			if got != tt.want {
				t.Errorf("ExtractLanguage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractDescription(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "extracts from meta description",
			html: `<html><head><meta name="description" content="Page description"></head></html>`,
			want: "Page description",
		},
		{
			name: "extracts from og:description",
			html: `<html><head><meta property="og:description" content="OG description"></head></html>`,
			want: "OG description",
		},
		{
			name: "full article",
			html: fullArticleHTML,
			want: "Scientists announce groundbreaking findings.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := newTestDoc(tt.html)
			got := ExtractDescription(doc)
			if got != tt.want {
				t.Errorf("ExtractDescription() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractMetaKeywords(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractMetaKeywords(doc)

	if len(got) == 0 {
		t.Error("ExtractMetaKeywords() should return keywords")
		return
	}

	hasScience := false
	for _, kw := range got {
		if kw == "science" {
			hasScience = true
			break
		}
	}
	if !hasScience {
		t.Error("Keywords should include 'science'")
	}
}

func TestExtractCanonical(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractCanonical(doc, "https://example.com/fallback")

	want := "https://example.com/news/discovery"
	if got != want {
		t.Errorf("ExtractCanonical() = %q, want %q", got, want)
	}
}

func TestExtractSiteName(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractSiteName(doc)

	want := "Science Daily"
	if got != want {
		t.Errorf("ExtractSiteName() = %q, want %q", got, want)
	}
}

func TestExtractTopImage(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractTopImage(doc, "https://example.com")

	if got == "" {
		t.Error("ExtractTopImage() should return an image URL")
	}
	if !strings.Contains(got, "discovery.jpg") {
		t.Errorf("ExtractTopImage() = %q, should contain og:image", got)
	}
}

func TestExtractImages(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractImages(doc, "https://example.com")

	if len(got) == 0 {
		t.Error("ExtractImages() should return images")
	}
}

func TestExtractVideos(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractVideos(doc, "https://example.com")

	if len(got) == 0 {
		t.Error("ExtractVideos() should return videos")
	}

	hasYouTube := false
	for _, v := range got {
		if strings.Contains(v, "youtube") {
			hasYouTube = true
			break
		}
	}
	if !hasYouTube {
		t.Error("Videos should include YouTube iframe")
	}
}

func TestExtractFavicon(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	got := ExtractFavicon(doc, "https://example.com")

	if got == "" {
		t.Error("ExtractFavicon() should return favicon URL")
	}
}

func TestContentExtractor(t *testing.T) {
	doc := newTestDoc(fullArticleHTML)
	extractor := New(doc, "https://example.com/news/article", "en")

	if extractor.Title() == "" {
		t.Error("ContentExtractor.Title() should not be empty")
	}

	if len(extractor.Authors(10)) == 0 {
		t.Error("ContentExtractor.Authors() should not be empty")
	}

	if extractor.PublishDate().Equal(time.Time{}) {
		t.Error("ContentExtractor.PublishDate() should not be zero")
	}

	if extractor.Text() == "" {
		t.Error("ContentExtractor.Text() should not be empty")
	}

	if extractor.Language() == "" {
		t.Error("ContentExtractor.Language() should not be empty")
	}

	if extractor.Description() == "" {
		t.Error("ContentExtractor.Description() should not be empty")
	}
}
