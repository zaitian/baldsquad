package runner

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestLimitedBufferCapsOutput(t *testing.T) {
	buf := &limitedBuffer{max: 5}
	n, err := buf.Write([]byte("hello world"))
	if err != nil || n != 11 {
		t.Fatalf("write should report full length without error, got n=%d err=%v", n, err)
	}
	if buf.String() != "hello" {
		t.Fatalf("expected capped output, got %q", buf.String())
	}
}

func TestNormalizeLanguageAliases(t *testing.T) {
	cases := map[string]string{
		"JS":          "javascript",
		"py":          "python",
		"golang":      "go",
		"C++":         "cpp",
		"cxx":         "cpp",
		"rb":          "ruby",
		"rs":          "rust",
		"kt":          "kotlin",
		"kts":         "kotlin",
		"cs":          "csharp",
		"C#":          "csharp",
		" Python3 ":   "python",
		"javascript":  "javascript",
		"unknown-lang": "unknown-lang",
	}
	for input, want := range cases {
		if got := NormalizeLanguage(input); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
	}
	for _, lang := range SupportedLanguages {
		if !IsSupportedLanguage(lang.ID) {
			t.Errorf("expected %q to be supported", lang.ID)
		}
	}
	if IsSupportedLanguage("cobol") {
		t.Errorf("cobol should not be supported")
	}
}

func TestLocalRunnerRejectsUnsupportedLanguage(t *testing.T) {
	local := &LocalRunner{}
	if _, err := local.Run(context.Background(), Request{Language: "cobol", Code: "DISPLAY 1", Timeout: time.Second}); err == nil {
		t.Fatalf("expected error for unsupported language")
	}
}

func TestLocalRunnerCoverage(t *testing.T) {
	available := (&LocalRunner{}).Available()
	for _, lang := range SupportedLanguages {
		if _, ok := available[lang.ID]; !ok {
			t.Errorf("language %q missing from LocalRunner availability map", lang.ID)
		}
	}
}

func TestLocalRunnerJavaScriptSuccessAndTimeout(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	local := &LocalRunner{}
	res, err := local.Run(context.Background(), Request{Language: "javascript", Code: `console.log("hello runner")`, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("run js: %v", err)
	}
	if res.Status != "success" || res.Stdout != "hello runner\n" {
		t.Fatalf("unexpected js result: %+v", res)
	}

	res, err = local.Run(context.Background(), Request{Language: "js", Code: `while (true) {}`, Timeout: 300 * time.Millisecond})
	if err != nil {
		t.Fatalf("run timeout: %v", err)
	}
	if res.Status != "timeout" {
		t.Fatalf("expected timeout status, got %+v", res)
	}
	if res.Language != "javascript" {
		t.Fatalf("expected normalized language, got %q", res.Language)
	}
}
