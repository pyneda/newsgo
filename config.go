package newsgo

import (
	"net/http"
	"time"
)

type Config struct {
	Language        string
	UserAgent       string
	Timeout         time.Duration
	Headers         map[string]string
	Cookies         []*http.Cookie
	Proxy           string
	FetchImages     bool
	FollowRedirects bool
	MaxAuthors      int
	MinWordCount    int
	MaxKeywords     int
	HTTPSuccessOnly bool
}

type Option func(*Config)

func defaultConfig() *Config {
	return &Config{
		Language:        "en",
		UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		Timeout:         30 * time.Second,
		Headers:         make(map[string]string),
		Cookies:         nil,
		Proxy:           "",
		FetchImages:     true,
		FollowRedirects: true,
		MaxAuthors:      10,
		MinWordCount:    300,
		MaxKeywords:     35,
		HTTPSuccessOnly: true,
	}
}

func WithLanguage(lang string) Option {
	return func(c *Config) {
		c.Language = lang
	}
}

func WithUserAgent(ua string) Option {
	return func(c *Config) {
		c.UserAgent = ua
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		c.Timeout = d
	}
}

func WithHeader(key, value string) Option {
	return func(c *Config) {
		c.Headers[key] = value
	}
}

func WithHeaders(headers map[string]string) Option {
	return func(c *Config) {
		for k, v := range headers {
			c.Headers[k] = v
		}
	}
}

func WithCookies(cookies []*http.Cookie) Option {
	return func(c *Config) {
		c.Cookies = cookies
	}
}

func WithProxy(proxy string) Option {
	return func(c *Config) {
		c.Proxy = proxy
	}
}

func WithFetchImages(fetch bool) Option {
	return func(c *Config) {
		c.FetchImages = fetch
	}
}

func WithFollowRedirects(follow bool) Option {
	return func(c *Config) {
		c.FollowRedirects = follow
	}
}

func WithMaxAuthors(max int) Option {
	return func(c *Config) {
		c.MaxAuthors = max
	}
}

func WithMinWordCount(min int) Option {
	return func(c *Config) {
		c.MinWordCount = min
	}
}

func WithMaxKeywords(max int) Option {
	return func(c *Config) {
		c.MaxKeywords = max
	}
}

func WithHTTPSuccessOnly(successOnly bool) Option {
	return func(c *Config) {
		c.HTTPSuccessOnly = successOnly
	}
}
