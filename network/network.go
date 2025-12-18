package network

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

type Response struct {
	URL        string
	StatusCode int
	HTML       string
	Headers    http.Header
	FinalURL   string
}

type Client struct {
	httpClient  *http.Client
	userAgent   string
	headers     map[string]string
	cookies     []*http.Cookie
	successOnly bool
}

type ClientOption func(*Client)

func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		userAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		headers:     make(map[string]string),
		successOnly: true,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

func WithUserAgent(ua string) ClientOption {
	return func(c *Client) {
		c.userAgent = ua
	}
}

func WithHTTPHeaders(headers map[string]string) ClientOption {
	return func(c *Client) {
		for k, v := range headers {
			c.headers[k] = v
		}
	}
}

func WithHTTPCookies(cookies []*http.Cookie) ClientOption {
	return func(c *Client) {
		c.cookies = cookies
	}
}

func WithProxy(proxyURL string) ClientOption {
	return func(c *Client) {
		if proxyURL != "" {
			if proxy, err := url.Parse(proxyURL); err == nil {
				c.httpClient.Transport = &http.Transport{
					Proxy: http.ProxyURL(proxy),
				}
			}
		}
	}
}

func WithSuccessOnly(successOnly bool) ClientOption {
	return func(c *Client) {
		c.successOnly = successOnly
	}
}

func (c *Client) Get(rawURL string) (*Response, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	for _, cookie := range c.cookies {
		req.AddCookie(cookie)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if c.successOnly && resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading body: %w", err)
	}

	return &Response{
		URL:        rawURL,
		StatusCode: resp.StatusCode,
		HTML:       string(body),
		Headers:    resp.Header,
		FinalURL:   resp.Request.URL.String(),
	}, nil
}

func (c *Client) GetWithMetaRefresh(rawURL string) (*Response, error) {
	resp, err := c.Get(rawURL)
	if err != nil {
		return nil, err
	}

	if redirectURL := extractMetaRefresh(resp.HTML); redirectURL != "" {
		return c.Get(redirectURL)
	}

	return resp, nil
}

func extractMetaRefresh(html string) string {
	re := regexp.MustCompile(`(?i)<meta[^>]*http-equiv=['"]?refresh['"]?[^>]*content=['"]?\d+;\s*url=['"]?([^'">\s]+)`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
