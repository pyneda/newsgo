package newsgo

import (
	"encoding/json"
	"time"

	"github.com/pyneda/newsgo/extractors"
	"github.com/pyneda/newsgo/network"
	"github.com/pyneda/newsgo/nlp"
	"github.com/pyneda/newsgo/parsers"
)

type Article struct {
	URL          string    `json:"url"`
	Title        string    `json:"title"`
	Text         string    `json:"text"`
	Paragraphs   []string  `json:"paragraphs,omitempty"`
	Authors      []string  `json:"authors"`
	PublishDate  time.Time `json:"publish_date,omitempty"`
	TopImage     string    `json:"top_image,omitempty"`
	Images       []string  `json:"images,omitempty"`
	Videos       []string  `json:"videos,omitempty"`
	Keywords     []string  `json:"keywords,omitempty"`
	MetaKeywords []string  `json:"meta_keywords,omitempty"`
	Language     string    `json:"language,omitempty"`
	Description  string    `json:"description,omitempty"`
	Canonical    string    `json:"canonical,omitempty"`
	SiteName     string    `json:"site_name,omitempty"`
	Favicon      string    `json:"favicon,omitempty"`
	HTML         string    `json:"-"`

	config     *Config
	doc        *parsers.Document
	downloaded bool
	parsed     bool
}

func NewArticle(url string, opts ...Option) *Article {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	return &Article{
		URL:    url,
		config: cfg,
	}
}

func (a *Article) Download() error {
	if a.downloaded {
		return nil
	}

	client := network.NewClient(
		network.WithTimeout(a.config.Timeout),
		network.WithUserAgent(a.config.UserAgent),
		network.WithHTTPHeaders(a.config.Headers),
		network.WithHTTPCookies(a.config.Cookies),
		network.WithProxy(a.config.Proxy),
		network.WithSuccessOnly(a.config.HTTPSuccessOnly),
	)

	resp, err := client.GetWithMetaRefresh(a.URL)
	if err != nil {
		return err
	}

	a.HTML = resp.HTML
	if resp.FinalURL != "" {
		a.URL = resp.FinalURL
	}
	a.downloaded = true

	return nil
}

func (a *Article) Parse() error {
	if a.parsed {
		return nil
	}

	if !a.downloaded && a.HTML == "" {
		if err := a.Download(); err != nil {
			return err
		}
	}

	doc, err := parsers.NewDocument(a.HTML, a.URL)
	if err != nil {
		return err
	}
	a.doc = doc

	doc.CleanDocument()

	extractor := extractors.New(doc, a.URL, a.config.Language)

	a.Title = extractor.Title()
	a.Authors = extractor.Authors(a.config.MaxAuthors)
	a.PublishDate = extractor.PublishDate()
	a.Paragraphs = extractor.Paragraphs()
	a.Text = extractor.Text()
	a.Description = extractor.Description()
	a.MetaKeywords = extractor.Keywords()
	a.Canonical = extractor.Canonical()
	a.SiteName = extractor.SiteName()
	a.Favicon = extractor.Favicon()

	if a.config.FetchImages {
		a.TopImage = extractor.TopImage()
		a.Images = extractor.Images()
	}

	a.Videos = extractor.Videos()

	if lang := extractor.Language(); lang != "" {
		a.Language = lang
	} else if a.config.Language != "" {
		a.Language = a.config.Language
	} else {
		a.Language = nlp.DetectLanguage(a.Text)
	}

	a.parsed = true
	return nil
}

func (a *Article) ExtractKeywords() {
	if a.Text == "" {
		return
	}
	lang := a.Language
	if lang == "" {
		lang = "en"
	}
	a.Keywords = nlp.ExtractKeywords(a.Text, lang, a.config.MaxKeywords)
}

func (a *Article) Build() error {
	if err := a.Download(); err != nil {
		return err
	}
	if err := a.Parse(); err != nil {
		return err
	}
	a.ExtractKeywords()
	return nil
}

func (a *Article) SetHTML(html string) {
	a.HTML = html
	a.downloaded = true
}

func (a *Article) IsDownloaded() bool {
	return a.downloaded
}

func (a *Article) IsParsed() bool {
	return a.parsed
}

func (a *Article) IsValid() bool {
	if a.Text == "" {
		return false
	}
	words := len(a.Text) / 5
	return words >= a.config.MinWordCount
}

func (a *Article) ToJSON() (string, error) {
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
