package handlers

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// dangerousMarkupPattern matches HTML constructs that have no place in plain-text
// comments or notes and could be abused for XSS if the content is ever rendered as HTML.
// Plain comparisons such as "a < b" are intentionally allowed.
var dangerousMarkupPattern = regexp.MustCompile(`(?i)<\s*/?\s*(script|iframe|object|embed|style|link|meta|form|svg|math|img|video|audio|details|marquee)\b|<\s*[a-z][^>]*\son[a-z]+\s*=|(?:java|vb)\s*script\s*:`)

var emailPattern = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

// cleanUserText strips control and zero-width characters and normalizes line endings.
func cleanUserText(raw string) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case unicode.IsControl(r), r == '\u200b', r == '\u200c', r == '\u200d', r == '\ufeff':
			// Drop invisible / control characters.
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// validatePlainText cleans user-provided plain text and enforces length and character rules.
// The second return value is a user-facing error message; it is empty when validation succeeds.
func validatePlainText(raw, label string, maxRunes int, allowEmpty bool) (string, string) {
	content := cleanUserText(raw)
	if content == "" {
		if allowEmpty {
			return "", ""
		}
		return "", label + "不能为空"
	}
	if utf8.RuneCountInString(content) > maxRunes {
		return "", fmt.Sprintf("%s不能超过 %d 字", label, maxRunes)
	}
	if dangerousMarkupPattern.MatchString(content) {
		return "", label + "不能包含 HTML 标签或脚本片段"
	}
	return content, ""
}

func validEmail(email string) bool {
	if len(email) == 0 || len(email) > 128 {
		return false
	}
	return emailPattern.MatchString(email)
}

// validateCover accepts an empty value, a short emoji/text icon, or an absolute http(s) image URL.
func validateCover(cover string) string {
	if cover == "" {
		return ""
	}
	if strings.HasPrefix(cover, "http://") || strings.HasPrefix(cover, "https://") {
		if len(cover) > 255 {
			return "封面 URL 不能超过 255 个字符"
		}
		u, err := url.Parse(cover)
		if err != nil || u.Host == "" {
			return "封面图片 URL 格式不正确"
		}
		return ""
	}
	if utf8.RuneCountInString(cover) > 8 {
		return "封面只能填写 emoji / 短文字，或 http(s) 图片 URL"
	}
	return ""
}
