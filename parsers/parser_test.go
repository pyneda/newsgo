package parsers

import (
	"testing"
)

const testHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Test Page</title>
    <meta name="description" content="Test description">
    <meta property="og:title" content="OG Title">
    <meta property="og:description" content="OG Description">
    <link rel="canonical" href="https://example.com/canonical">
</head>
<body>
    <header>Header content</header>
    <article id="main-article" class="article-content">
        <h1>Article Title</h1>
        <p class="lead">Lead paragraph with important content.</p>
        <p>Second paragraph with more details.</p>
        <a href="/relative/link">Relative Link</a>
        <a href="https://example.com/absolute">Absolute Link</a>
        <img src="/images/test.jpg" alt="Test image">
    </article>
    <footer>Footer content</footer>
</body>
</html>
`

func TestNewDocument(t *testing.T) {
	doc, err := NewDocument(testHTML, "https://example.com")
	if err != nil {
		t.Fatalf("NewDocument() error = %v", err)
	}

	if doc == nil {
		t.Fatal("NewDocument() returned nil")
	}

	if doc.URL == nil {
		t.Error("Document URL should not be nil")
	}

	if doc.URL.Host != "example.com" {
		t.Errorf("Document URL host = %q, want %q", doc.URL.Host, "example.com")
	}
}

func TestNewDocumentWithoutURL(t *testing.T) {
	doc, err := NewDocument(testHTML, "")
	if err != nil {
		t.Fatalf("NewDocument() error = %v", err)
	}

	if doc == nil {
		t.Fatal("NewDocument() returned nil")
	}
}

func TestNewDocumentInvalidHTML(t *testing.T) {
	doc, err := NewDocument("<invalid", "https://example.com")
	if err != nil {
		t.Fatalf("NewDocument() should handle invalid HTML gracefully, got error = %v", err)
	}
	if doc == nil {
		t.Fatal("NewDocument() returned nil for invalid HTML")
	}
}

func TestAbsoluteURL(t *testing.T) {
	doc, _ := NewDocument(testHTML, "https://example.com/page/")

	tests := []struct {
		name   string
		relURL string
		want   string
	}{
		{"relative path", "/images/test.jpg", "https://example.com/images/test.jpg"},
		{"relative to current", "other.html", "https://example.com/page/other.html"},
		{"absolute URL", "https://other.com/page", "https://other.com/page"},
		{"protocol relative", "//cdn.example.com/file.js", "https://cdn.example.com/file.js"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := doc.AbsoluteURL(tt.relURL)
			if got != tt.want {
				t.Errorf("AbsoluteURL(%q) = %q, want %q", tt.relURL, got, tt.want)
			}
		})
	}
}

func TestGetMetaContent(t *testing.T) {
	doc, _ := NewDocument(testHTML, "https://example.com")

	tests := []struct {
		name string
		want string
	}{
		{"description", "Test description"},
		{"og:title", "OG Title"},
		{"og:description", "OG Description"},
		{"nonexistent", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := doc.GetMetaContent(tt.name)
			if got != tt.want {
				t.Errorf("GetMetaContent(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestGetMetaContentBySelector(t *testing.T) {
	doc, _ := NewDocument(testHTML, "https://example.com")

	tests := []struct {
		selector string
		want     string
	}{
		{"meta[property='og:title']", "OG Title"},
		{"meta[name='description']", "Test description"},
		{"meta[property='nonexistent']", ""},
	}

	for _, tt := range tests {
		t.Run(tt.selector, func(t *testing.T) {
			got := doc.GetMetaContentBySelector(tt.selector)
			if got != tt.want {
				t.Errorf("GetMetaContentBySelector(%q) = %q, want %q", tt.selector, got, tt.want)
			}
		})
	}
}

func TestRemoveElements(t *testing.T) {
	doc, _ := NewDocument(testHTML, "https://example.com")

	doc.RemoveElements("header", "footer")

	if doc.Find("header").Length() > 0 {
		t.Error("header should be removed")
	}
	if doc.Find("footer").Length() > 0 {
		t.Error("footer should be removed")
	}
	if doc.Find("article").Length() == 0 {
		t.Error("article should not be removed")
	}
}

func TestCleanDocument(t *testing.T) {
	htmlWithScripts := `
	<html>
	<head><script>alert('xss')</script></head>
	<body>
		<p>Content</p>
		<style>.class { color: red; }</style>
		<iframe src="https://evil.com"></iframe>
	</body>
	</html>
	`

	doc, _ := NewDocument(htmlWithScripts, "")
	doc.CleanDocument()

	if doc.Find("script").Length() > 0 {
		t.Error("script tags should be removed")
	}
	if doc.Find("style").Length() > 0 {
		t.Error("style tags should be removed")
	}
	if doc.Find("iframe").Length() > 0 {
		t.Error("iframe tags should be removed")
	}
	if doc.Find("p").Length() == 0 {
		t.Error("p tags should not be removed")
	}
}

func TestOuterHTML(t *testing.T) {
	doc, _ := NewDocument("<div><p>Test</p></div>", "")
	sel := doc.Find("p")

	got := OuterHTML(sel)
	want := "<p>Test</p>"

	if got != want {
		t.Errorf("OuterHTML() = %q, want %q", got, want)
	}
}

func TestInnerHTML(t *testing.T) {
	doc, _ := NewDocument("<div><p>Test</p></div>", "")
	sel := doc.Find("div")

	got := InnerHTML(sel)

	if got != "<p>Test</p>" {
		t.Errorf("InnerHTML() = %q, want %q", got, "<p>Test</p>")
	}
}

func TestGetText(t *testing.T) {
	doc, _ := NewDocument("<p>  Hello World  </p>", "")
	sel := doc.Find("p")

	got := GetText(sel)
	want := "Hello World"

	if got != want {
		t.Errorf("GetText() = %q, want %q", got, want)
	}
}

func TestGetAttr(t *testing.T) {
	doc, _ := NewDocument(`<a href="https://example.com" class="link">Link</a>`, "")
	sel := doc.Find("a")

	tests := []struct {
		attr string
		want string
	}{
		{"href", "https://example.com"},
		{"class", "link"},
		{"nonexistent", ""},
	}

	for _, tt := range tests {
		got := GetAttr(sel, tt.attr)
		if got != tt.want {
			t.Errorf("GetAttr(%q) = %q, want %q", tt.attr, got, tt.want)
		}
	}
}

func TestHasAttr(t *testing.T) {
	doc, _ := NewDocument(`<a href="https://example.com">Link</a>`, "")
	sel := doc.Find("a")

	if !HasAttr(sel, "href") {
		t.Error("HasAttr('href') should return true")
	}
	if HasAttr(sel, "class") {
		t.Error("HasAttr('class') should return false")
	}
}

func TestNodeName(t *testing.T) {
	doc, _ := NewDocument("<div><p>Test</p></div>", "")

	if got := NodeName(doc.Find("div")); got != "div" {
		t.Errorf("NodeName() = %q, want %q", got, "div")
	}
	if got := NodeName(doc.Find("p")); got != "p" {
		t.Errorf("NodeName() = %q, want %q", got, "p")
	}
}

func TestCountChildren(t *testing.T) {
	doc, _ := NewDocument("<div><p>1</p><p>2</p><p>3</p></div>", "")
	sel := doc.Find("div")

	got := CountChildren(sel)
	want := 3

	if got != want {
		t.Errorf("CountChildren() = %d, want %d", got, want)
	}
}

func TestGetNodeLevel(t *testing.T) {
	doc, _ := NewDocument("<html><body><div><p><span>Deep</span></p></div></body></html>", "")

	bodyLevel := GetNodeLevel(doc.Find("body"))
	divLevel := GetNodeLevel(doc.Find("div"))
	spanLevel := GetNodeLevel(doc.Find("span"))

	if divLevel <= bodyLevel {
		t.Errorf("div level (%d) should be > body level (%d)", divLevel, bodyLevel)
	}
	if spanLevel <= divLevel {
		t.Errorf("span level (%d) should be > div level (%d)", spanLevel, divLevel)
	}
}

func TestIsSameNode(t *testing.T) {
	doc, _ := NewDocument("<div id='a'></div><div id='b'></div>", "")

	selA := doc.Find("#a")
	selA2 := doc.Find("#a")
	selB := doc.Find("#b")

	if !IsSameNode(selA, selA2) {
		t.Error("Same node should return true")
	}
	if IsSameNode(selA, selB) {
		t.Error("Different nodes should return false")
	}
}
