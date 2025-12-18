package network

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := NewClient()
	if client == nil {
		t.Fatal("NewClient() returned nil")
	}
	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
	if client.userAgent == "" {
		t.Error("userAgent should not be empty")
	}
}

func TestNewClientWithOptions(t *testing.T) {
	client := NewClient(
		WithTimeout(10*time.Second),
		WithUserAgent("TestAgent/1.0"),
		WithHTTPHeaders(map[string]string{"X-Custom": "Header"}),
		WithSuccessOnly(false),
	)

	if client.httpClient.Timeout != 10*time.Second {
		t.Errorf("Timeout = %v, want %v", client.httpClient.Timeout, 10*time.Second)
	}
	if client.userAgent != "TestAgent/1.0" {
		t.Errorf("userAgent = %q, want %q", client.userAgent, "TestAgent/1.0")
	}
	if client.headers["X-Custom"] != "Header" {
		t.Error("Custom header not set")
	}
	if client.successOnly != false {
		t.Error("successOnly should be false")
	}
}

func TestClientGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header should be set")
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body><h1>Test Page</h1></body></html>"))
	}))
	defer server.Close()

	client := NewClient()
	resp, err := client.Get(server.URL)

	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if resp == nil {
		t.Fatal("Get() returned nil response")
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, 200)
	}
	if resp.HTML == "" {
		t.Error("HTML should not be empty")
	}
	if resp.URL != server.URL {
		t.Errorf("URL = %q, want %q", resp.URL, server.URL)
	}
}

func TestClientGetHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(WithSuccessOnly(true))
	_, err := client.Get(server.URL)

	if err == nil {
		t.Error("Get() should return error for 404")
	}
}

func TestClientGetAllowHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Not Found"))
	}))
	defer server.Close()

	client := NewClient(WithSuccessOnly(false))
	resp, err := client.Get(server.URL)

	if err != nil {
		t.Fatalf("Get() with successOnly=false should not error, got %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, 404)
	}
}

func TestClientGetWithRedirect(t *testing.T) {
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>Final Page</body></html>"))
	})

	finalServer := httptest.NewServer(finalHandler)
	defer finalServer.Close()

	redirectHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, finalServer.URL, http.StatusFound)
	})

	redirectServer := httptest.NewServer(redirectHandler)
	defer redirectServer.Close()

	client := NewClient()
	resp, err := client.Get(redirectServer.URL)

	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if resp.FinalURL != finalServer.URL {
		t.Errorf("FinalURL = %q, want %q", resp.FinalURL, finalServer.URL)
	}
}

func TestClientGetWithMetaRefresh(t *testing.T) {
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>Final Page</body></html>"))
	})

	finalServer := httptest.NewServer(finalHandler)
	defer finalServer.Close()

	metaRefreshHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><meta http-equiv="refresh" content="0;url=` + finalServer.URL + `"></head></html>`))
	})

	metaServer := httptest.NewServer(metaRefreshHandler)
	defer metaServer.Close()

	client := NewClient()
	resp, err := client.GetWithMetaRefresh(metaServer.URL)

	if err != nil {
		t.Fatalf("GetWithMetaRefresh() error = %v", err)
	}
	if resp.HTML != "<html><body>Final Page</body></html>" {
		t.Error("GetWithMetaRefresh should follow meta refresh")
	}
}

func TestClientGetWithCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom-Header") != "CustomValue" {
			t.Error("Custom header not sent")
		}
		_, _ = w.Write([]byte("OK"))
	}))
	defer server.Close()

	client := NewClient(WithHTTPHeaders(map[string]string{
		"X-Custom-Header": "CustomValue",
	}))

	_, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
}

func TestClientGetWithCookies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value != "abc123" {
			t.Error("Cookie not sent correctly")
		}
		_, _ = w.Write([]byte("OK"))
	}))
	defer server.Close()

	client := NewClient(WithHTTPCookies([]*http.Cookie{
		{Name: "session", Value: "abc123"},
	}))

	_, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
}

func TestExtractMetaRefresh(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "standard meta refresh",
			html: `<html><head><meta http-equiv="refresh" content="0;url=https://example.com/page"></head></html>`,
			want: "https://example.com/page",
		},
		{
			name: "with delay",
			html: `<html><head><meta http-equiv="refresh" content="5; url=https://example.com/delayed"></head></html>`,
			want: "https://example.com/delayed",
		},
		{
			name: "no meta refresh",
			html: `<html><head><title>Normal Page</title></head></html>`,
			want: "",
		},
		{
			name: "case insensitive",
			html: `<html><head><META HTTP-EQUIV="Refresh" CONTENT="0;URL=https://example.com/upper"></head></html>`,
			want: "https://example.com/upper",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractMetaRefresh(tt.html)
			if got != tt.want {
				t.Errorf("extractMetaRefresh() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResponseStruct(t *testing.T) {
	resp := &Response{
		URL:        "https://example.com",
		StatusCode: 200,
		HTML:       "<html></html>",
		Headers:    http.Header{"Content-Type": []string{"text/html"}},
		FinalURL:   "https://example.com/final",
	}

	if resp.URL != "https://example.com" {
		t.Error("URL field incorrect")
	}
	if resp.StatusCode != 200 {
		t.Error("StatusCode field incorrect")
	}
	if resp.HTML != "<html></html>" {
		t.Error("HTML field incorrect")
	}
	if resp.Headers.Get("Content-Type") != "text/html" {
		t.Error("Headers field incorrect")
	}
	if resp.FinalURL != "https://example.com/final" {
		t.Error("FinalURL field incorrect")
	}
}
