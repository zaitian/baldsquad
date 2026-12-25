// Package runner executes user-submitted code snippets. It exposes a Runner
// interface with a local subprocess implementation and a hardened Docker
// sandbox implementation, plus a Dispatcher that queues requests with bounded
// concurrency.
package runner

import (
	"context"
	"errors"
	"strings"
	"time"
)

const maxOutput = 64 * 1024

var (
	ErrUnsupportedLanguage = errors.New("不支持的运行语言")
	ErrRuntimeUnavailable  = errors.New("当前服务器未安装该语言的运行环境")
	ErrBusy                = errors.New("当前运行请求较多，请稍后再试")
	ErrQueueTimeout        = errors.New("运行请求排队超时，请稍后再试")
)

// Result is the outcome of a code run, shared by all Runner implementations.
type Result struct {
	Status     string `json:"status"` // success | error | timeout
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMS int64  `json:"duration_ms"`
	Language   string `json:"language"`
}

// Language describes a language shown in the UI.
type Language struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SupportedLanguages is the ordered catalog of languages the API accepts.
var SupportedLanguages = []Language{
	{ID: "javascript", Name: "JavaScript"},
	{ID: "python", Name: "Python"},
	{ID: "go", Name: "Go"},
	{ID: "java", Name: "Java"},
	{ID: "c", Name: "C"},
	{ID: "cpp", Name: "C++"},
	{ID: "php", Name: "PHP"},
	{ID: "ruby", Name: "Ruby"},
	{ID: "rust", Name: "Rust"},
	{ID: "kotlin", Name: "Kotlin"},
	{ID: "csharp", Name: "C#"},
}

var languageAliases = map[string]string{
	"js":         "javascript",
	"py":         "python",
	"python3":    "python",
	"golang":     "go",
	"c++":        "cpp",
	"cxx":        "cpp",
	"rb":         "ruby",
	"rs":         "rust",
	"kt":         "kotlin",
	"kts":        "kotlin",
	"cs":         "csharp",
	"c#":         "csharp",
}

// NormalizeLanguage maps common aliases (js, py, c++ ...) to canonical IDs.
func NormalizeLanguage(raw string) string {
	lang := strings.ToLower(strings.TrimSpace(raw))
	if alias, ok := languageAliases[lang]; ok {
		return alias
	}
	return lang
}

// IsSupportedLanguage reports whether the language (after alias normalization)
// can be run by the platform.
func IsSupportedLanguage(raw string) bool {
	lang := NormalizeLanguage(raw)
	for _, item := range SupportedLanguages {
		if item.ID == lang {
			return true
		}
	}
	return false
}

// Request is a single code execution request.
type Request struct {
	Language string
	Code     string
	Timeout  time.Duration
}

// Runner executes code either locally or inside a sandbox.
type Runner interface {
	// Name identifies the runner implementation (local / docker).
	Name() string
	// Available reports which supported languages can run right now.
	Available() map[string]bool
	// Run executes the request, returning a Result even for compile or runtime errors.
	Run(ctx context.Context, req Request) (Result, error)
}

// Options selects and configures the runner implementation.
type Options struct {
	Mode        string
	MemoryMB    int
	CPUs        string
	PidsLimit   int
	Network     string
	ImagePrefix string
}

// New builds a Runner from options. Unknown modes fall back to the local runner.
func New(opts Options) Runner {
	if strings.EqualFold(strings.TrimSpace(opts.Mode), "docker") {
		return NewDockerRunner(DockerOptions{
			MemoryMB:    opts.MemoryMB,
			CPUs:        opts.CPUs,
			PidsLimit:   opts.PidsLimit,
			Network:     opts.Network,
			ImagePrefix: opts.ImagePrefix,
		})
	}
	return &LocalRunner{}
}
