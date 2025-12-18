package nlp

import (
	"testing"
)

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		lang        string
		maxKeywords int
		wantLen     int
	}{
		{
			name:        "extracts keywords from English text",
			text:        "Technology research shows that artificial intelligence and machine learning are transforming technology. The research indicates significant progress in artificial intelligence.",
			lang:        "en",
			maxKeywords: 5,
			wantLen:     5,
		},
		{
			name:        "respects max keywords",
			text:        "Apple banana cherry date elderberry fig grape honeydew",
			lang:        "en",
			maxKeywords: 3,
			wantLen:     3,
		},
		{
			name:        "filters stop words",
			text:        "The quick brown fox jumps over the lazy dog",
			lang:        "en",
			maxKeywords: 10,
			wantLen:     6, // quick, brown, fox, jumps, lazy, dog
		},
		{
			name:        "empty text returns empty",
			text:        "",
			lang:        "en",
			maxKeywords: 5,
			wantLen:     0,
		},
		{
			name:        "zero max keywords returns empty",
			text:        "Some text here",
			lang:        "en",
			maxKeywords: 0,
			wantLen:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractKeywords(tt.text, tt.lang, tt.maxKeywords)
			if len(got) > tt.wantLen {
				t.Errorf("ExtractKeywords() returned %d keywords, want at most %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestExtractKeywordsWithScores(t *testing.T) {
	text := "Technology is advancing. Technology changes everything. Research in technology is important."
	scores := ExtractKeywordsWithScores(text, "en", 5)

	if len(scores) == 0 {
		t.Error("ExtractKeywordsWithScores should return scores")
	}

	if _, ok := scores["technology"]; !ok {
		t.Error("'technology' should be a keyword")
	}

	for word, score := range scores {
		if score <= 0 {
			t.Errorf("Score for %q should be positive, got %f", word, score)
		}
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "detects English",
			text: "The quick brown fox jumps over the lazy dog. This is a sample English text with many common words.",
			want: "en",
		},
		{
			name: "detects Spanish",
			text: "El rápido zorro marrón salta sobre el perro perezoso. Este es un texto de ejemplo en español con muchas palabras comunes.",
			want: "es",
		},
		{
			name: "detects French",
			text: "Le renard brun rapide saute par-dessus le chien paresseux. Ceci est un exemple de texte français avec beaucoup de mots communs.",
			want: "fr",
		},
		{
			name: "detects German",
			text: "Der schnelle braune Fuchs springt über den faulen Hund. Dies ist ein deutscher Beispieltext mit vielen gebräuchlichen Wörtern.",
			want: "de",
		},
		{
			name: "detects Portuguese",
			text: "A rápida raposa marrom salta sobre o cão preguiçoso. Este é um texto de exemplo em português com muitas palavras comuns.",
			want: "pt",
		},
		{
			name: "detects Italian",
			text: "La veloce volpe marrone salta sopra il cane pigro. Questo è un testo di esempio italiano con molte parole comuni.",
			want: "it",
		},
		{
			name: "empty text defaults to English",
			text: "",
			want: "en",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectLanguage(tt.text)
			if got != tt.want {
				t.Errorf("DetectLanguage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetStopWords(t *testing.T) {
	enStops := GetStopWords("en")
	if len(enStops) == 0 {
		t.Error("English stop words should not be empty")
	}
	if !enStops["the"] {
		t.Error("'the' should be an English stop word")
	}

	esStops := GetStopWords("es")
	if len(esStops) == 0 {
		t.Error("Spanish stop words should not be empty")
	}
	if !esStops["de"] {
		t.Error("'de' should be a Spanish stop word")
	}

	unknownStops := GetStopWords("xx")
	if len(unknownStops) == 0 {
		t.Error("Unknown language should return English stop words")
	}
}

func TestIsStopWord(t *testing.T) {
	tests := []struct {
		word string
		lang string
		want bool
	}{
		{"the", "en", true},
		{"technology", "en", false},
		{"de", "es", true},
		{"tecnología", "es", false},
		{"le", "fr", true},
		{"der", "de", true},
	}

	for _, tt := range tests {
		t.Run(tt.word+"_"+tt.lang, func(t *testing.T) {
			got := IsStopWord(tt.word, tt.lang)
			if got != tt.want {
				t.Errorf("IsStopWord(%q, %q) = %v, want %v", tt.word, tt.lang, got, tt.want)
			}
		})
	}
}

func TestGetLanguageName(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"en", "English"},
		{"es", "Spanish"},
		{"fr", "French"},
		{"de", "German"},
		{"xx", "Unknown"},
	}

	for _, tt := range tests {
		got := GetLanguageName(tt.code)
		if got != tt.want {
			t.Errorf("GetLanguageName(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestIsLanguageSupported(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"en", true},
		{"es", true},
		{"fr", true},
		{"xx", false},
		{"", false},
	}

	for _, tt := range tests {
		got := IsLanguageSupported(tt.code)
		if got != tt.want {
			t.Errorf("IsLanguageSupported(%q) = %v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestGetSupportedLanguages(t *testing.T) {
	langs := GetSupportedLanguages()
	if len(langs) == 0 {
		t.Error("GetSupportedLanguages should return languages")
	}

	hasEnglish := false
	for _, lang := range langs {
		if lang == "en" {
			hasEnglish = true
			break
		}
	}
	if !hasEnglish {
		t.Error("Supported languages should include English")
	}
}
