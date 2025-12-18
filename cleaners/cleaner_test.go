package cleaners

import (
	"strings"
	"testing"
)

func TestCleanHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "removes script tags",
			input: "<p>Hello</p><script>alert('xss')</script><p>World</p>",
			want:  "<p>Hello</p><p>World</p>",
		},
		{
			name:  "removes style tags",
			input: "<p>Hello</p><style>.class { color: red; }</style><p>World</p>",
			want:  "<p>Hello</p><p>World</p>",
		},
		{
			name:  "removes HTML comments",
			input: "<p>Hello</p><!-- This is a comment --><p>World</p>",
			want:  "<p>Hello</p><p>World</p>",
		},
		{
			name:  "normalizes whitespace",
			input: "<p>Hello</p>   \n\n   <p>World</p>",
			want:  "<p>Hello</p> <p>World</p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanHTML(tt.input)
			if got != tt.want {
				t.Errorf("CleanHTML() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStripTags(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "strips all HTML tags",
			input: "<p>Hello <strong>World</strong></p>",
			want:  "Hello World",
		},
		{
			name:  "handles nested tags",
			input: "<div><p><span>Nested</span> content</p></div>",
			want:  "Nested content",
		},
		{
			name:  "removes script content",
			input: "<p>Text</p><script>var x = 1;</script><p>More</p>",
			want:  "Text More",
		},
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StripTags(tt.input)
			if got != tt.want {
				t.Errorf("StripTags() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCleanText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "normalizes spaces",
			input: "Hello    World",
			want:  "Hello World",
		},
		{
			name:  "normalizes tabs",
			input: "Hello\t\tWorld",
			want:  "Hello World",
		},
		{
			name:  "normalizes newlines",
			input: "Hello\n\n\nWorld",
			want:  "Hello World",
		},
		{
			name:  "trims whitespace",
			input: "  Hello World  ",
			want:  "Hello World",
		},
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanText(tt.input)
			if got != tt.want {
				t.Errorf("CleanText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReplaceEntities(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "replaces nbsp",
			input: "Hello&nbsp;World",
			want:  "Hello World",
		},
		{
			name:  "replaces lt and gt",
			input: "&lt;tag&gt;",
			want:  "<tag>",
		},
		{
			name:  "replaces ampersand",
			input: "A &amp; B",
			want:  "A & B",
		},
		{
			name:  "replaces quotes",
			input: "&quot;Hello&quot; &apos;World&apos;",
			want:  "\"Hello\" 'World'",
		},
		{
			name:  "replaces smart quotes",
			input: "&ldquo;Smart&rdquo; &lsquo;quotes&rsquo;",
			want:  "\"Smart\" 'quotes'",
		},
		{
			name:  "replaces dashes",
			input: "em&mdash;dash en&ndash;dash",
			want:  "em—dash en–dash",
		},
		{
			name:  "replaces numeric entities",
			input: "&#65;&#66;&#67;",
			want:  "ABC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReplaceEntities(tt.input)
			if got != tt.want {
				t.Errorf("ReplaceEntities() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizeHTML(t *testing.T) {
	input := `<p>Safe content</p><script>alert('xss')</script><a href="javascript:alert('xss')">link</a>`
	got := SanitizeHTML(input)

	if strings.Contains(got, "<script>") {
		t.Error("SanitizeHTML should remove script tags")
	}
	if strings.Contains(got, "javascript:") {
		t.Error("SanitizeHTML should remove javascript URLs")
	}
	if !strings.Contains(got, "Safe content") {
		t.Error("SanitizeHTML should preserve safe content")
	}
}

func TestTruncateText(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		maxLen int
		want   string
	}{
		{
			name:   "no truncation needed",
			text:   "Short text",
			maxLen: 100,
			want:   "Short text",
		},
		{
			name:   "truncates at word boundary",
			text:   "This is a longer text that needs truncation",
			maxLen: 20,
			want:   "This is a longer...",
		},
		{
			name:   "exact length",
			text:   "Exact",
			maxLen: 5,
			want:   "Exact",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TruncateText(tt.text, tt.maxLen)
			if got != tt.want {
				t.Errorf("TruncateText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeWhitespace(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello   World", "Hello World"},
		{"  Trim  me  ", "Trim me"},
		{"\t\tTabs\t\t", "Tabs"},
		{"", ""},
	}

	for _, tt := range tests {
		got := NormalizeWhitespace(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeWhitespace(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
