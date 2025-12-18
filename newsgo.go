package newsgo

import (
	"github.com/pyneda/newsgo/extractors"
	"github.com/pyneda/newsgo/nlp"
	"github.com/pyneda/newsgo/parsers"
)

const Version = "0.0.1"

func Parse(url string, opts ...Option) (*Article, error) {
	article := NewArticle(url, opts...)
	if err := article.Build(); err != nil {
		return nil, err
	}
	return article, nil
}

func ParseHTML(html string, url string, opts ...Option) (*Article, error) {
	article := NewArticle(url, opts...)
	article.SetHTML(html)
	if err := article.Parse(); err != nil {
		return nil, err
	}
	article.ExtractKeywords()
	return article, nil
}

func Fulltext(html string, language string) string {
	doc, err := parsers.NewDocument(html, "")
	if err != nil {
		return ""
	}
	doc.CleanDocument()
	return extractors.ExtractBody(doc, language)
}

func Title(html string) string {
	doc, err := parsers.NewDocument(html, "")
	if err != nil {
		return ""
	}
	return extractors.ExtractTitle(doc)
}

func Authors(html string) []string {
	doc, err := parsers.NewDocument(html, "")
	if err != nil {
		return nil
	}
	return extractors.ExtractAuthors(doc, 10)
}

func Keywords(text string, language string, max int) []string {
	if language == "" {
		language = "en"
	}
	if max <= 0 {
		max = 35
	}
	return nlp.ExtractKeywords(text, language, max)
}

func DetectLanguage(text string) string {
	return nlp.DetectLanguage(text)
}

func SupportedLanguages() []string {
	return nlp.GetSupportedLanguages()
}
