package extractors

import (
	"time"

	"github.com/pyneda/newsgo/parsers"
)

type ContentExtractor struct {
	doc     *parsers.Document
	baseURL string
	lang    string
}

func New(doc *parsers.Document, baseURL string, lang string) *ContentExtractor {
	return &ContentExtractor{
		doc:     doc,
		baseURL: baseURL,
		lang:    lang,
	}
}

func (e *ContentExtractor) Title() string {
	return ExtractTitle(e.doc)
}

func (e *ContentExtractor) Authors(maxAuthors int) []string {
	return ExtractAuthors(e.doc, maxAuthors)
}

func (e *ContentExtractor) PublishDate() time.Time {
	return ExtractPublishDate(e.doc, e.baseURL)
}

func (e *ContentExtractor) Text() string {
	return ExtractBody(e.doc, e.lang)
}

func (e *ContentExtractor) Paragraphs() []string {
	return ExtractParagraphs(e.doc, e.lang)
}

func (e *ContentExtractor) TopImage() string {
	return ExtractTopImage(e.doc, e.baseURL)
}

func (e *ContentExtractor) Images() []string {
	return ExtractImages(e.doc, e.baseURL)
}

func (e *ContentExtractor) Videos() []string {
	return ExtractVideos(e.doc, e.baseURL)
}

func (e *ContentExtractor) Language() string {
	return ExtractLanguage(e.doc)
}

func (e *ContentExtractor) Description() string {
	return ExtractDescription(e.doc)
}

func (e *ContentExtractor) Keywords() []string {
	return ExtractMetaKeywords(e.doc)
}

func (e *ContentExtractor) Canonical() string {
	return ExtractCanonical(e.doc, e.baseURL)
}

func (e *ContentExtractor) SiteName() string {
	return ExtractSiteName(e.doc)
}

func (e *ContentExtractor) Favicon() string {
	return ExtractFavicon(e.doc, e.baseURL)
}
