package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DockerRunner executes snippets inside short-lived, hardened containers:
// read-only root filesystem, no network, CPU / memory / PID limits, dropped
// capabilities and no privilege escalation. One image per language.
//
// Source code is streamed via stdin into a tmpfs inside the container, so the
// runner never bind-mounts host paths (safe with Docker-outside-of-Docker).
type DockerRunner struct {
	binary      string
	imagePrefix string
	memoryMB    int
	cpus        string
	pidsLimit   int
	network     string

	mu        sync.Mutex
	checked   map[string]bool
	checkedAt time.Time
}

// DockerOptions configures the sandbox limits.
type DockerOptions struct {
	Binary      string
	ImagePrefix string
	MemoryMB    int
	CPUs        string
	PidsLimit   int
	Network     string
}

type dockerSpec struct {
	// memoryMB overrides the global limit when the language toolchain needs more memory.
	memoryMB int
	env      []string
	command  []string
}

var dockerLanguages = map[string]dockerSpec{
	"javascript": {command: []string{"sh", "-c", `cat > /tmp/main.js && node /tmp/main.js`}},
	"python":     {command: []string{"sh", "-c", `cat > /tmp/main.py && python3 /tmp/main.py`}},
	"php":        {command: []string{"sh", "-c", `cat > /tmp/main.php && php /tmp/main.php`}},
	"ruby":       {command: []string{"sh", "-c", `cat > /tmp/main.rb && ruby /tmp/main.rb`}},
	"go": {
		memoryMB: 256,
		// The Go runner image ships a prewarmed read-only GOCACHE at /opt/gocache so
		// compiling a snippet only builds the snippet itself.
		env: []string{"GOTOOLCHAIN=local", "CGO_ENABLED=0"},
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/main.go && printf 'module snippet\n\ngo 1.21\n' > /tmp/build/go.mod && cd /tmp/build && go build -o /tmp/build/snippet . && /tmp/build/snippet`},
	},
	"java": {
		memoryMB: 512,
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/Main.java && cd /tmp/build && javac -J-Xmx64m Main.java && java -XX:-UsePerfData -Xmx64m -cp /tmp/build Main`},
	},
	"c": {
		memoryMB: 256,
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/main.c && gcc -O0 -o /tmp/build/snippet /tmp/build/main.c && /tmp/build/snippet`},
	},
	"cpp": {
		memoryMB: 256,
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/main.cpp && g++ -O0 -o /tmp/build/snippet /tmp/build/main.cpp && /tmp/build/snippet`},
	},
	"rust": {
		memoryMB: 512,
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/main.rs && rustc --edition 2021 -C opt-level=0 -o /tmp/build/snippet /tmp/build/main.rs && /tmp/build/snippet`},
	},
	"kotlin": {
		memoryMB: 1024,
		env:      []string{"JAVA_OPTS=-Xmx512m"},
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/Main.kt && kotlinc /tmp/build/Main.kt -include-runtime -d /tmp/build/main.jar && java -XX:-UsePerfData -Xmx128m -jar /tmp/build/main.jar`},
	},
	"csharp": {
		memoryMB: 512,
		command: []string{"sh", "-c",
			`mkdir -p /tmp/build && cat > /tmp/build/main.cs && mcs -out:/tmp/build/snippet.exe /tmp/build/main.cs && mono /tmp/build/snippet.exe`},
	},
}

const dockerAvailableTTL = 15 * time.Second

// NewDockerRunner applies safe defaults for any zero-valued option.
func NewDockerRunner(opts DockerOptions) *DockerRunner {
	if strings.TrimSpace(opts.Binary) == "" {
		opts.Binary = "docker"
	}
	if strings.TrimSpace(opts.ImagePrefix) == "" {
		opts.ImagePrefix = "baldsquad-runner-"
	}
	if opts.MemoryMB <= 0 {
		opts.MemoryMB = 128
	}
	if strings.TrimSpace(opts.CPUs) == "" {
		opts.CPUs = "0.5"
	}
	if opts.PidsLimit <= 0 {
		opts.PidsLimit = 64
	}
	if strings.TrimSpace(opts.Network) == "" {
		opts.Network = "none"
	}
	return &DockerRunner{
		binary:      opts.Binary,
		imagePrefix: opts.ImagePrefix,
		memoryMB:    opts.MemoryMB,
		cpus:        opts.CPUs,
		pidsLimit:   opts.PidsLimit,
		network:     opts.Network,
		checked:     map[string]bool{},
	}
}

func (r *DockerRunner) Name() string { return "docker" }

func (r *DockerRunner) imageFor(language string) string {
	return r.imagePrefix + language + ":latest"
}

func (r *DockerRunner) imageExists(language string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, r.binary, "image", "inspect", r.imageFor(language)).Run() == nil
}

func (r *DockerRunner) Available() map[string]bool {
	out := make(map[string]bool, len(dockerLanguages))
	if _, err := exec.LookPath(r.binary); err != nil {
		for language := range dockerLanguages {
			out[language] = false
		}
		return out
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.checkedAt.IsZero() || time.Since(r.checkedAt) > dockerAvailableTTL {
		checked := make(map[string]bool, len(dockerLanguages))
		for language := range dockerLanguages {
			checked[language] = r.imageExists(language)
		}
		r.checked = checked
		r.checkedAt = time.Now()
	}
	for language := range dockerLanguages {
		out[language] = r.checked[language]
	}
	return out
}

func (r *DockerRunner) memoryFor(spec dockerSpec) int {
	if spec.memoryMB > r.memoryMB {
		return spec.memoryMB
	}
	return r.memoryMB
}

// dockerArgs builds the `docker run` argument list with all sandbox hardening flags.
func (r *DockerRunner) dockerArgs(language, containerName string) ([]string, error) {
	spec, ok := dockerLanguages[language]
	if !ok {
		return nil, ErrUnsupportedLanguage
	}
	memoryMB := r.memoryFor(spec)
	args := []string{
		"run", "--rm", "-i",
		"--name", containerName,
		"--network", r.network,
		"--read-only",
		"--tmpfs", "/tmp:rw,exec,nosuid,size=64m,mode=1777",
		"--memory", strconv.Itoa(memoryMB) + "m",
		"--memory-swap", strconv.Itoa(memoryMB) + "m",
		"--cpus", r.cpus,
		"--pids-limit", strconv.Itoa(r.pidsLimit),
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
	}
	for _, envVar := range append([]string{"HOME=/tmp", "TMPDIR=/tmp"}, spec.env...) {
		args = append(args, "-e", envVar)
	}
	args = append(args, r.imageFor(language))
	args = append(args, spec.command...)
	return args, nil
}

func randomContainerName() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("baldsquad-run-%d", time.Now().UnixNano())
	}
	return "baldsquad-run-" + hex.EncodeToString(buf)
}

func (r *DockerRunner) removeContainer(name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, r.binary, "rm", "-f", name).Run()
}

func (r *DockerRunner) Run(ctx context.Context, req Request) (Result, error) {
	language := NormalizeLanguage(req.Language)
	if _, ok := dockerLanguages[language]; !ok {
		return Result{}, ErrUnsupportedLanguage
	}
	if _, err := exec.LookPath(r.binary); err != nil {
		return Result{}, ErrRuntimeUnavailable
	}
	if !r.imageExists(language) {
		return Result{}, ErrRuntimeUnavailable
	}

	name := randomContainerName()
	args, err := r.dockerArgs(language, name)
	if err != nil {
		return Result{}, err
	}

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, r.binary, args...)
	cmd.Stdin = strings.NewReader(req.Code)
	stdout := &limitedBuffer{max: maxOutput}
	stderr := &limitedBuffer{max: maxOutput}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	started := time.Now()
	runErr := cmd.Run()
	elapsed := time.Since(started).Milliseconds()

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
			// Killing the CLI leaves the container running: force-remove it.
			res.Status = "timeout"
			r.removeContainer(name)
			if res.Stderr == "" {
				res.Stderr = "运行超时，请检查是否存在死循环或长时间等待"
			}
		} else if res.Stderr == "" {
			res.Stderr = runErr.Error()
		}
	}
	return res, nil
}
