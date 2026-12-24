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

const maxOutput = 64 * 1024

type Result struct {
	Status     string `json:"status"` // success | error | timeout
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMS int64  `json:"duration_ms"`
	Language   string `json:"language"`
}

type languageSpec struct {
	file       string
	candidates []string
	// goFile enables creating a temporary go.mod so `go run` works outside a module.
	goModule bool
}

var languages = map[string]languageSpec{
	"javascript": {file: "main.js", candidates: []string{"node"}},
	"python":     {file: "main.py", candidates: []string{"python", "python3"}},
	"go":         {file: "main.go", candidates: []string{"go"}, goModule: true},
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

// Available reports which languages can run on this host.
func Available() map[string]bool {
	out := map[string]bool{}
	for name, spec := range languages {
		out[name] = findCommand(spec.candidates) != ""
	}
	return out
}

func Run(ctx context.Context, language, code string, timeout time.Duration) (Result, error) {
	spec, ok := languages[language]
	if !ok {
		return Result{}, errors.New("不支持的运行语言")
	}
	bin := findCommand(spec.candidates)
	if bin == "" {
		return Result{}, errors.New("当前服务器未安装该语言的运行环境")
	}

	dir, err := os.MkdirTemp("", "baldsquad-run-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, spec.file), []byte(code), 0o644); err != nil {
		return Result{}, err
	}

	env := append(os.Environ(), "PYTHONIOENCODING=utf-8", "NODE_NO_WARNINGS=1")
	if runtime.GOOS == "windows" {
		env = append(env, "PYTHONUTF8=1")
	}

	started := time.Now()
	var binPath string
	var cmdArgs []string

	if spec.goModule {
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module snippet\n\ngo 1.21\n"), 0o644); err != nil {
			return Result{}, err
		}
		exeName := "snippet"
		if runtime.GOOS == "windows" {
			exeName += ".exe"
		}
		exePath := filepath.Join(dir, exeName)
		buildCtx, cancelBuild := context.WithTimeout(ctx, 45*time.Second)
		build := exec.CommandContext(buildCtx, bin, "build", "-o", exePath, ".")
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
		binPath = exePath
	} else {
		binPath = bin
		cmdArgs = []string{spec.file}
		if language == "python" {
			cmdArgs = []string{"-u", spec.file}
		}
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
