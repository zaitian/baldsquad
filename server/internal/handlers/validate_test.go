package handlers

import (
	"strings"
	"testing"
)

func TestCleanUserText(t *testing.T) {
	raw := "  hello\r\nworld\u200b\x00\t!"
	got := cleanUserText(raw)
	if got != "hello\nworld\t!" {
		t.Fatalf("unexpected cleaned text: %q", got)
	}
}

func TestValidatePlainText(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		label    string
		maxRunes int
		allow    bool
		want     string
		wantErr  bool
	}{
		{name: "plain text", raw: " 你好，世界 ", label: "评论内容", maxRunes: 10, want: "你好，世界"},
		{name: "comparison allowed", raw: "a < b and c > d", label: "笔记内容", maxRunes: 50, want: "a < b and c > d"},
		{name: "empty rejected", raw: "   ", label: "评论内容", maxRunes: 10, wantErr: true},
		{name: "empty allowed", raw: " \n ", label: "笔记内容", maxRunes: 10, allow: true, want: ""},
		{name: "too long by runes", raw: strings.Repeat("字", 11), label: "评论内容", maxRunes: 10, wantErr: true},
		{name: "script tag", raw: "<script>alert(1)</script>", label: "评论内容", maxRunes: 100, wantErr: true},
		{name: "event handler", raw: "<img src=x onerror=alert(1)>", label: "评论内容", maxRunes: 100, wantErr: true},
		{name: "javascript scheme", raw: "javascript:alert(1)", label: "评论内容", maxRunes: 100, wantErr: true},
		{name: "vue template tag allowed", raw: "<template><div>{{ a }}</div></template>", label: "笔记内容", maxRunes: 100, want: "<template><div>{{ a }}</div></template>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, msg := validatePlainText(tc.raw, tc.label, tc.maxRunes, tc.allow)
			if tc.wantErr {
				if msg == "" {
					t.Fatalf("expected validation error, got %q", got)
				}
				return
			}
			if msg != "" {
				t.Fatalf("unexpected validation error: %s", msg)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestValidateCover(t *testing.T) {
	valid := []string{"", "📘", "JS", "https://example.com/cover.png", "http://cdn.example.com/a/b.jpg"}
	for _, cover := range valid {
		if msg := validateCover(cover); msg != "" {
			t.Fatalf("expected cover %q to be valid, got %q", cover, msg)
		}
	}
	invalid := []string{"这是一段很长的封面文字", "ftp://example.com/a.png", "https://", "http:///no-host"}
	for _, cover := range invalid {
		if msg := validateCover(cover); msg == "" {
			t.Fatalf("expected cover %q to be invalid", cover)
		}
	}
}

func TestValidEmail(t *testing.T) {
	valid := []string{"a@b.co", "first.last+tag@example.com"}
	for _, email := range valid {
		if !validEmail(email) {
			t.Fatalf("expected %q to be valid", email)
		}
	}
	invalid := []string{"", "plain", "a@b", "a b@c.com", "@example.com", "a@.com", strings.Repeat("a", 130) + "@b.co"}
	for _, email := range invalid {
		if validEmail(email) {
			t.Fatalf("expected %q to be invalid", email)
		}
	}
}
