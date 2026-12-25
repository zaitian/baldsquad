package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type localSpec struct {
	file     string
	requires [][]string
	kind     string // interpreted | go | java | c | cpp | rust | kotlin | csharp
}

var localLanguages = map[string]localSpec{
	"javascript": {file: "main.js", requires: [][]string{{"node"}}, kind: "interpreted"},
	"python":     {file: "main.py", requires: [][]string{{"python", "python3"}}, kind: "interpreted"},
	"php":        {file: "main.php", requires: [][]string{{"php"}}, kind: "interpreted"},
	"ruby":       {file: "main.rb", requires: [][]string{{"ruby"}}, kind: "interpreted"},
	"go":         {file: "main.go", requires: [][]string{{"go"}}, kind: "go"},
	"java":       {file: "Main.java", requires: [][]string{{"javac"}, {"java"}}, kind: "java"},
	"c":          {file: "main.c", requires: [][]string{{"gcc", "cc"}}, kind: "c"},
	"cpp":        {file: "main.cpp", requires: [][]string{{"g++", "c++"}}, kind: "cpp"},
	"rust":       {file: "main.rs", requires: [][]string{{"rustc"}}, kind: "rust"},
	"kotlin":     {file: "Main.kt", requires: [][]string{{"kotlinc"}, {"java"}}, kind: "kotlin"},
	"csharp":     {file: "main.cs", requires: [][]string{{"mcs"}, {"mono"}}, kind: "csharp"},
}

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	remaining := l.max - l.buf.Len()
	if remaining > 0 {
		if len(p) > remaining {
			l.buf.Write(p[:remaining])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

func (l *limitedBuffer) String() string { return l.buf.String() }

func findCommand(candidates []string) string {
	for _, name := range candidates {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// resolveCommands checks that every required command group has an available binary.
func resolveCommands(groups [][]string) ([]string, bool) {
	out := make([]string, 0, len(groups))
	for _, candidates := range groups {
		bin := findCommand(candidates)
		if bin == "" {
			return nil, false
		}
		out = append(out, bin)
	}
	return out, true
}

// LocalRunner runs snippets as unprivileged-enough local subprocesses with
// temporary directories, output caps and hard timeouts. Intended for
// development or trusted single-tenant deployments.
type LocalRunner struct{}

func (r *LocalRunner) Name() string { return "local" }

func (r *LocalRunner) Available() map[string]bool {
	out := make(map[string]bool, len(localLanguages))
	for language, spec := range localLanguages {
		_, ok := resolveCommands(spec.requires)
		out[language] = ok
	}
	return out
}

func executableName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

func runnerEnv() []string {
	env := append(os.Environ(), "PYTHONIOENCODING=utf-8", "NODE_NO_WARNINGS=1")
	if runtime.GOOS == "windows" {
		env = append(env, "PYTHONUTF8=1")
	}
	return env
}

func (r *LocalRunner) Run(ctx context.Context, req Request) (Result, error) {
	language := NormalizeLanguage(req.Language)
	spec, ok := localLanguages[language]
	if !ok {
		return Result{}, ErrUnsupportedLanguage
	}
	bins, ok := resolveCommands(spec.requires)
	if !ok {
		return Result{}, ErrRuntimeUnavailable
	}

	dir, err := os.MkdirTemp("", "baldsquad-run-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, spec.file), []byte(req.Code), 0o644); err != nil {
		return Result{}, err
	}
	env := runnerEnv()
	started := time.Now()

	var binPath string
	var cmdArgs []string

	switch spec.kind {
	case "interpreted":
		binPath = bins[0]
		cmdArgs = []string{spec.file}
		switch {
		case language == "python":
			cmdArgs = []string{"-u", spec.file}
		case language == "php":
			cmdArgs = []string{spec.file}
		}
	default:
		buildBin, buildArgs, runBin, runArgs := localBuildCommands(spec.kind, bins, dir)
		if spec.kind == "go" {
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module snippet\n\ngo 1.21\n"), 0o644); err != nil {
				return Result{}, err
			}
		}
		buildCtx, cancelBuild := context.WithTimeout(ctx, 45*time.Second)
		build := exec.CommandContext(buildCtx, buildBin, buildArgs...)
		build.Dir = dir
		build.Env = env
		buildOut := &limitedBuffer{max: 8 * 1024}
		build.Stdout = buildOut
		build.Stderr = buildOut
		buildErr := build.Run()
		buildTimedOut := errors.Is(buildCtx.Err(), context.DeadlineExceeded)
		cancelBuild()
		if buildErr != nil {
			stderrText := strings.TrimSpace(buildOut.String())
			if stderrText == "" {
				stderrText = buildErr.Error()
			}
			status := "error"
			if buildTimedOut {
				status = "timeout"
				stderrText = "编译超时，请检查代码或稍后重试\n" + stderrText
			}
			return Result{
				Status:     status,
				Stderr:     stderrText,
				DurationMS: time.Since(started).Milliseconds(),
				Language:   language,
			}, nil
		}
		binPath = runBin
		cmdArgs = runArgs
	}

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, binPath, cmdArgs...)
	cmd.Dir = dir
	cmd.Env = env
	stdout := &limitedBuffer{max: maxOutput}
	stderr := &limitedBuffer{max: maxOutput}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	runStarted := time.Now()
	runErr := cmd.Run()
	elapsed := time.Since(runStarted).Milliseconds()

	res := Result{
		Status:     "success",
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		DurationMS: elapsed,
		Language:   language,
	}
	if runErr != nil {
		res.Status = "error"
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			res.Status = "timeout"
			if res.Stderr == "" {
				res.Stderr = "运行超时，请检查是否存在死循环或长时间等待"
			}
		} else if res.Stderr == "" {
			res.Stderr = runErr.Error()
		}
	}
	return res, nil
}

func localBuildCommands(kind string, bins []string, dir string) (buildBin string, buildArgs []string, runBin string, runArgs []string) {
	exeName := executableName("snippet")
	exePath := filepath.Join(dir, exeName)
	switch kind {
	case "go":
		return bins[0], []string{"build", "-o", exePath, "."}, exePath, nil
	case "java":
		return bins[0], []string{"Main.java"}, bins[1], []string{"-cp", dir, "Main"}
	case "c":
		return bins[0], []string{"-O0", "-o", exePath, "main.c"}, exePath, nil
	case "cpp":
		return bins[0], []string{"-O0", "-o", exePath, "main.cpp"}, exePath, nil
	case "rust":
		return bins[0], []string{"--edition", "2021", "-C", "opt-level=0", "-o", exePath, "main.rs"}, exePath, nil
	case "kotlin":
		return bins[0], []string{"Main.kt", "-include-runtime", "-d", "main.jar"}, bins[1], []string{"-XX:-UsePerfData", "-Xmx128m", "-jar", "main.jar"}
	case "csharp":
		return bins[0], []string{"-out:" + exePath, "main.cs"}, bins[1], []string{exePath}
	}
	return bins[0], nil, bins[0], nil
}
