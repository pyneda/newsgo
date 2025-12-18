package newsgo_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/pyneda/newsgo"
)

const sampleHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Breaking News: Major Discovery - News Site</title>
    <meta property="og:title" content="Breaking News: Major Discovery">
    <meta property="og:description" content="Scientists have made a groundbreaking discovery that could change everything.">
    <meta name="author" content="John Smith">
    <meta property="article:published_time" content="2024-01-15T10:30:00Z">
    <link rel="canonical" href="https://example.com/news/major-discovery">
</head>
<body>
    <article>
        <h1>Breaking News: Major Discovery</h1>
        <div class="byline">By John Smith</div>
        <time datetime="2024-01-15">January 15, 2024</time>

        <p>Scientists at the research institute have announced a major breakthrough in renewable energy technology. The discovery could revolutionize how we generate and store clean energy.</p>

        <p>The research team, led by Dr. Jane Doe, spent years developing this new technology. Their findings show that the new method is both more efficient and more cost-effective than current solutions.</p>

        <p>According to the lead researcher, "This is a game-changer for the entire energy industry. We believe this technology could be implemented within the next decade."</p>

        <p>The implications of this discovery extend far beyond just energy production. Environmental experts suggest that widespread adoption could significantly reduce carbon emissions worldwide.</p>

        <p>Industry leaders have already expressed interest in the technology. Several major corporations have begun discussions about potential partnerships with the research team.</p>
    </article>
</body>
</html>
`

func TestParseHTML(t *testing.T) {
	article, err := newsgo.ParseHTML(sampleHTML, "https://example.com/news/major-discovery")
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}

	if article.Title != "Breaking News: Major Discovery" {
		t.Errorf("Title = %q, want %q", article.Title, "Breaking News: Major Discovery")
	}

	if len(article.Authors) == 0 || article.Authors[0] != "John Smith" {
		t.Errorf("Authors = %v, want [John Smith]", article.Authors)
	}

	if article.Language != "en" {
		t.Errorf("Language = %q, want %q", article.Language, "en")
	}

	if !strings.Contains(article.Text, "renewable energy") {
		t.Error("Text should contain 'renewable energy'")
	}

	if article.PublishDate.IsZero() {
		t.Error("PublishDate should not be zero")
	}

	if len(article.Keywords) == 0 {
		t.Error("Keywords should not be empty")
	}

	t.Logf("Title: %s", article.Title)
	t.Logf("Authors: %v", article.Authors)
	t.Logf("Language: %s", article.Language)
	t.Logf("Publish Date: %s", article.PublishDate)
	t.Logf("Keywords count: %d", len(article.Keywords))
	t.Logf("Text length: %d chars", len(article.Text))
}

func TestFulltext(t *testing.T) {
	text := newsgo.Fulltext(sampleHTML, "en")
	if text == "" {
		t.Error("Fulltext should not be empty")
	}
	if !strings.Contains(text, "renewable energy") {
		t.Error("Fulltext should contain 'renewable energy'")
	}
}

func TestTitle(t *testing.T) {
	title := newsgo.Title(sampleHTML)
	if title != "Breaking News: Major Discovery" {
		t.Errorf("Title = %q, want %q", title, "Breaking News: Major Discovery")
	}
}

func TestKeywords(t *testing.T) {
	text := "The technology research team discovered new energy solutions. The energy research shows promising results for technology advancement."
	keywords := newsgo.Keywords(text, "en", 5)
	if len(keywords) == 0 {
		t.Error("Keywords should not be empty")
	}
	t.Logf("Extracted keywords: %v", keywords)
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"The quick brown fox jumps over the lazy dog", "en"},
		{"El rápido zorro marrón salta sobre el perro perezoso", "es"},
		{"Le rapide renard brun saute par-dessus le chien paresseux", "fr"},
	}

	for _, tt := range tests {
		got := newsgo.DetectLanguage(tt.text)
		if got != tt.want {
			t.Errorf("DetectLanguage(%q) = %q, want %q", tt.text[:20]+"...", got, tt.want)
		}
	}
}

func TestArticleWithOptions(t *testing.T) {
	article, err := newsgo.ParseHTML(
		sampleHTML,
		"https://example.com/news/major-discovery",
		newsgo.WithLanguage("en"),
		newsgo.WithMaxKeywords(10),
		newsgo.WithFetchImages(false),
	)
	if err != nil {
		t.Fatalf("ParseHTML with options failed: %v", err)
	}

	if article.Title == "" {
		t.Error("Title should not be empty")
	}
}

func TestNewArticle(t *testing.T) {
	article := newsgo.NewArticle("https://example.com/article")
	if article == nil {
		t.Fatal("NewArticle returned nil")
	}
	if article.URL != "https://example.com/article" {
		t.Errorf("URL = %q, want %q", article.URL, "https://example.com/article")
	}
	if article.IsDownloaded() {
		t.Error("New article should not be downloaded")
	}
	if article.IsParsed() {
		t.Error("New article should not be parsed")
	}
}

func TestArticleSetHTML(t *testing.T) {
	article := newsgo.NewArticle("https://example.com/article")
	article.SetHTML(sampleHTML)

	if !article.IsDownloaded() {
		t.Error("Article should be marked as downloaded after SetHTML")
	}

	err := article.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if !article.IsParsed() {
		t.Error("Article should be marked as parsed")
	}

	if article.Title == "" {
		t.Error("Title should not be empty after parsing")
	}
}

func TestArticleToJSON(t *testing.T) {
	article, err := newsgo.ParseHTML(sampleHTML, "https://example.com/news/article")
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}

	jsonStr, err := article.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}

	if jsonStr == "" {
		t.Error("ToJSON() should not return empty string")
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Fatalf("ToJSON() returned invalid JSON: %v", err)
	}

	if parsed["title"] != article.Title {
		t.Error("JSON title should match article title")
	}
	if parsed["url"] != article.URL {
		t.Error("JSON url should match article URL")
	}
}

func TestArticleIsValid(t *testing.T) {
	article, _ := newsgo.ParseHTML(sampleHTML, "https://example.com/article",
		newsgo.WithMinWordCount(10),
	)

	if !article.IsValid() {
		t.Error("Article with sufficient text should be valid")
	}

	shortArticle, _ := newsgo.ParseHTML(
		"<html><body><p>Short.</p></body></html>",
		"https://example.com/short",
		newsgo.WithMinWordCount(1000),
	)
	if shortArticle.IsValid() {
		t.Error("Article with insufficient text should be invalid")
	}
}

func TestArticleDescription(t *testing.T) {
	article, _ := newsgo.ParseHTML(sampleHTML, "https://example.com/article")
	if article.Description == "" {
		t.Error("Description should not be empty")
	}
	if !strings.Contains(article.Description, "groundbreaking discovery") {
		t.Error("Description should contain og:description content")
	}
}

func TestArticleCanonical(t *testing.T) {
	article, _ := newsgo.ParseHTML(sampleHTML, "https://example.com/article")
	want := "https://example.com/news/major-discovery"
	if article.Canonical != want {
		t.Errorf("Canonical = %q, want %q", article.Canonical, want)
	}
}

func TestArticlePublishDateParsing(t *testing.T) {
	article, _ := newsgo.ParseHTML(sampleHTML, "https://example.com/article")

	if article.PublishDate.IsZero() {
		t.Error("PublishDate should be parsed")
		return
	}

	expected := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	if !article.PublishDate.Equal(expected) {
		t.Errorf("PublishDate = %v, want %v", article.PublishDate, expected)
	}
}

func TestAuthorsExtraction(t *testing.T) {
	article, _ := newsgo.ParseHTML(sampleHTML, "https://example.com/article")

	if len(article.Authors) == 0 {
		t.Error("Authors should not be empty")
		return
	}

	if article.Authors[0] != "John Smith" {
		t.Errorf("Authors[0] = %q, want %q", article.Authors[0], "John Smith")
	}
}

func TestSupportedLanguages(t *testing.T) {
	langs := newsgo.SupportedLanguages()
	if len(langs) == 0 {
		t.Error("SupportedLanguages() should return languages")
	}

	hasEnglish := false
	hasSpanish := false
	for _, lang := range langs {
		if lang == "en" {
			hasEnglish = true
		}
		if lang == "es" {
			hasSpanish = true
		}
	}
	if !hasEnglish {
		t.Error("Supported languages should include English")
	}
	if !hasSpanish {
		t.Error("Supported languages should include Spanish")
	}
}

func TestVersion(t *testing.T) {
	if newsgo.Version == "" {
		t.Error("Version should not be empty")
	}
}

func TestAllConfigOptions(t *testing.T) {
	article, err := newsgo.ParseHTML(
		sampleHTML,
		"https://example.com/article",
		newsgo.WithLanguage("en"),
		newsgo.WithUserAgent("TestBot/1.0"),
		newsgo.WithTimeout(10*time.Second),
		newsgo.WithHeader("X-Test", "Value"),
		newsgo.WithHeaders(map[string]string{"X-Another": "Header"}),
		newsgo.WithFetchImages(true),
		newsgo.WithFollowRedirects(true),
		newsgo.WithMaxAuthors(5),
		newsgo.WithMinWordCount(50),
		newsgo.WithMaxKeywords(20),
		newsgo.WithHTTPSuccessOnly(true),
	)

	if err != nil {
		t.Fatalf("ParseHTML with all options failed: %v", err)
	}

	if article.Title == "" {
		t.Error("Title should not be empty")
	}
}

func TestExtractKeywordsManually(t *testing.T) {
	article := newsgo.NewArticle("https://example.com/article")
	article.SetHTML(sampleHTML)

	err := article.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(article.Keywords) > 0 {
		t.Error("Keywords should be empty before ExtractKeywords()")
	}

	article.ExtractKeywords()

	if len(article.Keywords) == 0 {
		t.Error("Keywords should not be empty after ExtractKeywords()")
	}
}
