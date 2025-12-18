package parsers

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

type Document struct {
	*goquery.Document
	URL *url.URL
}

func NewDocument(htmlContent string, baseURL string) (*Document, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	var parsedURL *url.URL
	if baseURL != "" {
		parsedURL, _ = url.Parse(baseURL)
	}

	return &Document{
		Document: doc,
		URL:      parsedURL,
	}, nil
}

func (d *Document) AbsoluteURL(relURL string) string {
	if relURL == "" {
		return ""
	}

	parsed, err := url.Parse(relURL)
	if err != nil {
		return ""
	}

	if parsed.IsAbs() {
		return relURL
	}

	if d.URL == nil {
		return relURL
	}

	return d.URL.ResolveReference(parsed).String()
}

func (d *Document) GetMetaContent(name string) string {
	var content string

	d.Find("meta").Each(func(_ int, s *goquery.Selection) {
		if content != "" {
			return
		}
		if nameAttr, exists := s.Attr("name"); exists && strings.EqualFold(nameAttr, name) {
			content, _ = s.Attr("content")
		}
		if propAttr, exists := s.Attr("property"); exists && strings.EqualFold(propAttr, name) {
			content, _ = s.Attr("content")
		}
	})

	return strings.TrimSpace(content)
}

func (d *Document) GetMetaContentBySelector(selector string) string {
	var content string
	d.Find(selector).Each(func(_ int, s *goquery.Selection) {
		if content == "" {
			content, _ = s.Attr("content")
		}
	})
	return strings.TrimSpace(content)
}

func (d *Document) RemoveElements(selectors ...string) {
	for _, sel := range selectors {
		d.Find(sel).Remove()
	}
}

func (d *Document) CleanDocument() {
	removeSelectors := []string{
		"script", "style", "iframe", "noscript", "object", "embed",
		"form", "input", "textarea", "button", "select",
		"[style*='display:none']", "[style*='display: none']",
		"[class*='hidden']", "[aria-hidden='true']",
	}
	d.RemoveElements(removeSelectors...)
}

func OuterHTML(s *goquery.Selection) string {
	if s.Length() == 0 {
		return ""
	}
	node := s.Get(0)
	var buf bytes.Buffer
	if err := html.Render(&buf, node); err != nil {
		return ""
	}
	return buf.String()
}

func InnerHTML(s *goquery.Selection) string {
	html, _ := s.Html()
	return html
}

func GetText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}

func GetAttr(s *goquery.Selection, attr string) string {
	val, _ := s.Attr(attr)
	return strings.TrimSpace(val)
}

func HasAttr(s *goquery.Selection, attr string) bool {
	_, exists := s.Attr(attr)
	return exists
}

func NodeName(s *goquery.Selection) string {
	if s.Length() == 0 {
		return ""
	}
	return goquery.NodeName(s)
}

func CountChildren(s *goquery.Selection) int {
	return s.Children().Length()
}

func GetNodeLevel(s *goquery.Selection) int {
	level := 0
	current := s.Parent()
	for current.Length() > 0 {
		level++
		current = current.Parent()
	}
	return level
}

func IsSameNode(a, b *goquery.Selection) bool {
	if a.Length() == 0 || b.Length() == 0 {
		return false
	}
	return a.Get(0) == b.Get(0)
}
