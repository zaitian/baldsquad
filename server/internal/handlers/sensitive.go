package handlers

import (
	"os"
	"strings"

	"baldsquad/server/internal/config"
)

// defaultSensitiveWords is a small built-in baseline. Deployments can extend or
// replace the list through SENSITIVE_WORD_FILE and SENSITIVE_WORDS.
var defaultSensitiveWords = []string{
	"代考", "办证", "博彩", "赌博", "色情", "毒品", "枪支", "刷单", "加微信", "代写论文",
}

type sensitiveFilter struct {
	words []string
}

func parseSensitiveWords(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == '，' || r == ';' || r == '；' || r == '|'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || strings.HasPrefix(p, "#") {
			continue
		}
		out = append(out, p)
	}
	return out
}

func newSensitiveFilter(cfg *config.Config) *sensitiveFilter {
	words := append([]string{}, defaultSensitiveWords...)
	if cfg != nil {
		if path := strings.TrimSpace(cfg.SensitiveWordFile); path != "" {
			if data, err := os.ReadFile(path); err == nil {
				words = append(words, parseSensitiveWords(string(data))...)
			}
		}
		words = append(words, parseSensitiveWords(cfg.ExtraSensitiveWords)...)
	}
	seen := map[string]bool{}
	unique := make([]string, 0, len(words))
	for _, w := range words {
		key := strings.ToLower(strings.TrimSpace(w))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, key)
	}
	return &sensitiveFilter{words: unique}
}

// Match returns the first sensitive word contained in content, or an empty
// string when the content is acceptable.
func (f *sensitiveFilter) Match(content string) string {
	if f == nil {
		return ""
	}
	lower := strings.ToLower(content)
	for _, word := range f.words {
		if strings.Contains(lower, word) {
			return word
		}
	}
	return ""
}
