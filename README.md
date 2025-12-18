# newsgo

A Go library for extracting article text and metadata from web pages, inspired by the newspaper4k Python library.

Features: 

- Article text extraction
- Title, authors, publish date extraction
- Image and video extraction
- Keyword extraction
- Language detection
- Multi-language support (en, es, fr, de, pt, it)


## Usage

```go
// Parse from URL
article, err := newsgo.Parse("https://example.com/article")
if err != nil {
    log.Fatal(err)
}
fmt.Println(article.Title)
fmt.Println(article.Text)
fmt.Println(article.Authors)

// Parse from HTML
article, err := newsgo.ParseHTML(html, "https://example.com/article")

// Extract just the text
text := newsgo.Fulltext(html, "en")

// Extract keywords
keywords := newsgo.Keywords(text, "en", 10)

// Detect language
lang := newsgo.DetectLanguage(text)
```




