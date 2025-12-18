package extractors

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/pyneda/newsgo/cleaners"
	"github.com/pyneda/newsgo/parsers"
)

type scoreWeights struct {
	bottomNegativeScore float64
	boostScore          float64
	parentNode          float64
	parentParentNode    float64
	nodeCountThreshold  int
	negativeThreshold   float64
	negativeBoost       float64
	boostMaxSteps       int
	boostMinStopwords   int
}

var defaultWeights = scoreWeights{
	bottomNegativeScore: 0.25,
	boostScore:          30.0,
	parentNode:          1.0,
	parentParentNode:    0.4,
	nodeCountThreshold:  15,
	negativeThreshold:   40.0,
	negativeBoost:       5.0,
	boostMaxSteps:       3,
	boostMinStopwords:   5,
}

var defaultStopWords = map[string]bool{
	"the": true, "and": true, "a": true, "of": true, "to": true, "in": true,
	"is": true, "that": true, "it": true, "with": true, "for": true, "as": true,
	"was": true, "on": true, "are": true, "be": true, "by": true, "this": true,
	"an": true, "at": true, "have": true, "from": true, "has": true, "not": true,
	"but": true, "or": true, "which": true, "what": true, "who": true, "when": true,
	"where": true, "how": true, "why": true, "if": true, "can": true, "will": true,
	"de": true, "la": true, "el": true, "en": true, "que": true, "y": true,
	"es": true, "un": true, "una": true, "los": true, "las": true, "del": true,
	"se": true, "con": true, "por": true, "para": true, "su": true, "al": true,
}

func ExtractBody(doc *parsers.Document, lang string) string {
	paragraphs := ExtractParagraphs(doc, lang)
	return strings.Join(paragraphs, "\n\n")
}

func ExtractParagraphs(doc *parsers.Document, lang string) []string {
	if paragraphs := extractParagraphsFromSchema(doc); len(paragraphs) > 0 {
		return paragraphs
	}

	if paragraphs := extractParagraphsByGravity(doc, lang); len(paragraphs) > 0 {
		return paragraphs
	}

	if paragraphs := extractParagraphsFromSelectors(doc); len(paragraphs) > 0 {
		return paragraphs
	}

	return extractParagraphsByDensity(doc)
}

func extractParagraphsFromSchema(doc *parsers.Document) []string {
	content := extractFromSchema(doc)
	if content == "" {
		return nil
	}
	return splitIntoParagraphs(content)
}

func extractParagraphsByGravity(doc *parsers.Document, lang string) []string {
	boostHighlyLikelyNodes(doc)

	candidates := computeFeatures(doc, lang)
	if len(candidates) == 0 {
		return nil
	}

	parentNodes := computeGravityScores(candidates)
	if len(parentNodes) == 0 {
		return nil
	}

	sort.Slice(parentNodes, func(i, j int) bool {
		return getGravityScore(parentNodes[i]) > getGravityScore(parentNodes[j])
	})

	return extractParagraphsFromNode(parentNodes[0])
}

func extractParagraphsFromSelectors(doc *parsers.Document) []string {
	selectors := []string{
		"article",
		"[role='main']",
		".post-content",
		".article-content",
		".article-body",
		".entry-content",
		".content-body",
		".story-body",
		"#article-body",
		"#articleBody",
		".main-content",
	}

	for _, sel := range selectors {
		var paragraphs []string
		doc.Find(sel).Each(func(_ int, s *goquery.Selection) {
			if len(paragraphs) > 0 {
				return
			}
			if s.Find("p").Length() < 3 {
				return
			}
			paragraphs = extractParagraphsFromNode(s)
		})
		if len(paragraphs) > 0 {
			return paragraphs
		}
	}

	return nil
}

func extractParagraphsByDensity(doc *parsers.Document) []string {
	type scored struct {
		node  *goquery.Selection
		score float64
	}

	var candidates []scored

	doc.Find("div, section, article, main").Each(func(_ int, s *goquery.Selection) {
		if shouldSkipElement(s) {
			return
		}

		textLen := len(s.Text())
		if textLen < 25 {
			return
		}

		linkLen := 0
		s.Find("a").Each(func(_ int, a *goquery.Selection) {
			linkLen += len(a.Text())
		})

		if linkLen > 0 && float64(linkLen)/float64(textLen) > 0.5 {
			return
		}

		paragraphCount := s.Find("p").Length()
		score := float64(textLen) * (1 - float64(linkLen)/float64(textLen))
		score *= math.Log10(float64(paragraphCount) + 1)

		candidates = append(candidates, scored{s, score})
	})

	var best *scored
	for i := range candidates {
		if best == nil || candidates[i].score > best.score {
			best = &candidates[i]
		}
	}

	if best != nil {
		return extractParagraphsFromNode(best.node)
	}

	// Fallback: collect all paragraphs
	var paragraphs []string
	doc.Find("p").Each(func(_ int, p *goquery.Selection) {
		text := cleaners.CleanText(p.Text())
		if len(text) > 20 {
			paragraphs = append(paragraphs, text)
		}
	})

	return paragraphs
}

func extractParagraphsFromNode(node *goquery.Selection) []string {
	var paragraphs []string

	node.Find("p").Each(func(_ int, p *goquery.Selection) {
		text := cleaners.CleanText(p.Text())
		if len(text) > 0 {
			paragraphs = append(paragraphs, text)
		}
	})

	if len(paragraphs) == 0 {
		// No <p> tags, split by double newlines or treat as single paragraph
		text := cleaners.CleanText(node.Text())
		if text != "" {
			paragraphs = splitIntoParagraphs(text)
		}
	}

	return paragraphs
}

func splitIntoParagraphs(text string) []string {
	parts := regexp.MustCompile(`\n\s*\n`).Split(text, -1)
	var paragraphs []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			paragraphs = append(paragraphs, p)
		}
	}
	if len(paragraphs) == 0 && text != "" {
		return []string{text}
	}
	return paragraphs
}

func extractFromSchema(doc *parsers.Document) string {
	var content string

	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		if content != "" {
			return
		}
		jsonText := s.Text()
		re := regexp.MustCompile(`"articleBody"\s*:\s*"([^"]+)"`)
		matches := re.FindStringSubmatch(jsonText)
		if len(matches) > 1 {
			content = matches[1]
			content = strings.ReplaceAll(content, "\\n", "\n")
			content = strings.ReplaceAll(content, "\\\"", "\"")
			content = strings.ReplaceAll(content, "\\\\", "\\")
		}
	})

	if content == "" {
		doc.Find("[itemprop='articleBody']").Each(func(_ int, s *goquery.Selection) {
			if content == "" {
				content = s.Text()
			}
		})
	}

	return cleaners.CleanText(content)
}


func boostHighlyLikelyNodes(doc *parsers.Document) {
	doc.Find("p, pre, td, article, div").Each(func(_ int, s *goquery.Selection) {
		boost := getHighlyLikelyBoost(s)
		if boost > 0 {
			updateScore(s, boost*defaultWeights.parentNode)
		}
	})
}

func getHighlyLikelyBoost(s *goquery.Selection) float64 {
	if s.Is("article") {
		return 30.0
	}

	class, _ := s.Attr("class")
	id, _ := s.Attr("id")
	lower := strings.ToLower(class + " " + id)

	patterns := []string{
		"articlebody", "article-body", "articlecontent", "article-content",
		"article", "main-content", "main-article", "story", "story-body",
	}

	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return 25.0
		}
	}

	if itemprop, exists := s.Attr("itemprop"); exists {
		if strings.EqualFold(itemprop, "articlebody") {
			return 35.0
		}
	}

	return 0.0
}

func computeFeatures(doc *parsers.Document, lang string) []*goquery.Selection {
	var candidates []*goquery.Selection
	nodes := getNodesToCheck(doc)

	sort.Slice(nodes, func(i, j int) bool {
		return parsers.GetNodeLevel(nodes[i]) > parsers.GetNodeLevel(nodes[j])
	})

	for _, node := range nodes {
		text := strings.TrimSpace(node.Text())
		if text == "" {
			continue
		}

		stopCount, wordCount := countStopwords(text, lang)
		highLink := isHighLinkDensity(node)

		node.SetAttr("stop_words", strconv.Itoa(stopCount))
		node.SetAttr("word_count", strconv.Itoa(wordCount))
		node.SetAttr("is_highlink", strconv.Itoa(boolToInt(highLink)))

		if stopCount > 2 && !highLink {
			candidates = append(candidates, node)
		}
	}

	return candidates
}

func getNodesToCheck(doc *parsers.Document) []*goquery.Selection {
	var nodes []*goquery.Selection
	seen := make(map[*goquery.Selection]bool)

	for _, tag := range []string{"p", "pre", "td", "article"} {
		doc.Find(tag).Each(func(_ int, s *goquery.Selection) {
			if !seen[s] {
				seen[s] = true
				nodes = append(nodes, s)
			}
		})
	}

	for _, attr := range []string{"articlebody", "article", "story", "paragraph"} {
		doc.Find("div[class*='" + attr + "'], div[id*='" + attr + "']").Each(func(_ int, s *goquery.Selection) {
			if !seen[s] {
				seen[s] = true
				nodes = append(nodes, s)
			}
		})
	}

	if len(nodes) < 5 {
		doc.Find("div").Each(func(_ int, s *goquery.Selection) {
			if !seen[s] {
				seen[s] = true
				nodes = append(nodes, s)
			}
		})
	}

	return nodes
}

func computeGravityScores(candidates []*goquery.Selection) []*goquery.Selection {
	parentMap := make(map[*goquery.Selection]bool)
	boostDiscount := 1.0
	count := len(candidates)
	bottomNeg := float64(count) * defaultWeights.bottomNegativeScore

	for i, node := range candidates {
		boostScore := 0.0

		if isBoostable(node, candidates) {
			boostScore = defaultWeights.boostScore / boostDiscount
			boostDiscount += 1.0
		}

		if count > defaultWeights.nodeCountThreshold {
			distFromEnd := float64(count - i)
			if distFromEnd <= bottomNeg {
				booster := bottomNeg - distFromEnd
				boostScore = -math.Pow(booster, 2)
				if math.Abs(boostScore) > defaultWeights.negativeThreshold {
					boostScore = defaultWeights.negativeBoost
				}
			}
		}

		stopCount := 0
		if attr, exists := node.Attr("stop_words"); exists {
			stopCount, _ = strconv.Atoi(attr)
		}

		upscore := float64(stopCount) + boostScore

		parent := node.Parent()
		if parent.Length() > 0 {
			updateScore(parent, upscore)
			updateNodeCount(parent, 1)
			parentMap[parent] = true

			grandparent := parent.Parent()
			if grandparent.Length() > 0 {
				updateScore(grandparent, upscore*defaultWeights.parentParentNode)
				updateNodeCount(grandparent, 1)
				parentMap[grandparent] = true
			}
		}
	}

	var result []*goquery.Selection
	for node := range parentMap {
		if node != nil && node.Length() > 0 {
			result = append(result, node)
		}
	}

	return result
}

func isBoostable(node *goquery.Selection, candidates []*goquery.Selection) bool {
	nodeName := goquery.NodeName(node)
	siblings := walkPrevSiblings(node)

	for i, sib := range siblings {
		if i >= defaultWeights.boostMaxSteps {
			break
		}
		if goquery.NodeName(sib) != nodeName {
			continue
		}
		if attr, exists := sib.Attr("stop_words"); exists {
			stopCount, _ := strconv.Atoi(attr)
			if stopCount > defaultWeights.boostMinStopwords {
				return true
			}
		}
	}

	return false
}

func walkPrevSiblings(node *goquery.Selection) []*goquery.Selection {
	var siblings []*goquery.Selection
	current := node.Prev()
	for current.Length() > 0 {
		siblings = append(siblings, current)
		current = current.Prev()
	}
	return siblings
}

func updateScore(node *goquery.Selection, delta float64) {
	if node == nil || node.Length() == 0 {
		return
	}
	current := getGravityScore(node)
	node.SetAttr("gravityScore", strconv.FormatFloat(current+delta, 'f', 6, 64))
}

func updateNodeCount(node *goquery.Selection, delta int) {
	if node == nil || node.Length() == 0 {
		return
	}
	current := 0
	if attr, exists := node.Attr("gravityNodes"); exists {
		current, _ = strconv.Atoi(attr)
	}
	node.SetAttr("gravityNodes", strconv.Itoa(current+delta))
}

func getGravityScore(node *goquery.Selection) float64 {
	if node == nil || node.Length() == 0 {
		return 0
	}
	if attr, exists := node.Attr("gravityScore"); exists {
		score, _ := strconv.ParseFloat(attr, 64)
		return score
	}
	return 0
}

func countStopwords(text string, lang string) (stopCount, wordCount int) {
	words := strings.Fields(strings.ToLower(text))
	wordCount = len(words)
	for _, word := range words {
		if defaultStopWords[word] {
			stopCount++
		}
	}
	return
}

func isHighLinkDensity(node *goquery.Selection) bool {
	if node == nil || node.Length() == 0 {
		return false
	}

	textLen := len(strings.TrimSpace(node.Text()))
	if textLen == 0 {
		return true
	}

	linkLen := 0
	node.Find("a").Each(func(_ int, a *goquery.Selection) {
		linkLen += len(strings.TrimSpace(a.Text()))
	})

	return float64(linkLen)/float64(textLen) > 0.5
}

func shouldSkipElement(s *goquery.Selection) bool {
	class, _ := s.Attr("class")
	id, _ := s.Attr("id")
	lower := strings.ToLower(class + " " + id)

	skipPatterns := []string{
		"comment", "disqus", "footer", "header", "menu", "nav", "sidebar",
		"widget", "banner", "ad-", "-ad", "social", "related", "share",
		"copyright", "cookie", "popup", "modal",
	}

	for _, pattern := range skipPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	if s.Is("footer") || s.Closest("footer").Length() > 0 {
		return true
	}

	return false
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
