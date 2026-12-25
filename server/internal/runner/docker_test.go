package runner

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDockerRunnerDefaultOptions(t *testing.T) {
	r := NewDockerRunner(DockerOptions{})
	if r.binary != "docker" || r.imagePrefix != "baldsquad-runner-" || r.memoryMB != 128 ||
		r.cpus != "0.5" || r.pidsLimit != 64 || r.network != "none" {
		t.Fatalf("unexpected defaults: %+v", r)
	}
}

func TestDockerArgsHardeningFlags(t *testing.T) {
	r := NewDockerRunner(DockerOptions{ImagePrefix: "test-runner-"})
	args, err := r.dockerArgs("javascript", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs: %v", err)
	}
	wantPairs := [][2]string{
		{"--network", "none"},
		{"--memory", "128m"},
		{"--memory-swap", "128m"},
		{"--cpus", "0.5"},
		{"--pids-limit", "64"},
		{"--cap-drop", "ALL"},
		{"--security-opt", "no-new-privileges"},
		{"--tmpfs", "/tmp:rw,exec,nosuid,size=64m,mode=1777"},
	}
	for _, pair := range wantPairs {
		if !containsPair(args, pair[0], pair[1]) {
			t.Errorf("expected args to contain %s %s, got %v", pair[0], pair[1], args)
		}
	}
	for _, flag := range []string{"--read-only", "--rm", "-i"} {
		if !slices.Contains(args, flag) {
			t.Errorf("expected args to contain %s, got %v", flag, args)
		}
	}
	if slices.Contains(args, "--volume") || slices.Contains(args, "-v") {
		t.Errorf("docker runner must not bind-mount host paths, got %v", args)
	}
	if !slices.Contains(args, "test-runner-javascript:latest") {
		t.Errorf("expected per-language image, got %v", args)
	}
	if !strings.Contains(args[len(args)-1], "/tmp/main.js") {
		t.Errorf("expected node command for javascript, got %v", args)
	}
}

func TestDockerArgsLanguageMemoryOverrides(t *testing.T) {
	r := NewDockerRunner(DockerOptions{})
	goArgs, err := r.dockerArgs("go", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs go: %v", err)
	}
	if !containsPair(goArgs, "--memory", "256m") {
		t.Errorf("expected go memory override 256m, got %v", goArgs)
	}
	javaArgs, err := r.dockerArgs("java", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs java: %v", err)
	}
	if !containsPair(javaArgs, "--memory", "512m") {
		t.Errorf("expected java memory override 512m, got %v", javaArgs)
	}
	// A larger global limit still raises language limits.
	big := NewDockerRunner(DockerOptions{MemoryMB: 1024})
	bigJava, _ := big.dockerArgs("java", "bs-test")
	if !containsPair(bigJava, "--memory", "1024m") {
		t.Errorf("expected global memory override to apply, got %v", bigJava)
	}
	rustArgs, err := r.dockerArgs("rust", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs rust: %v", err)
	}
	if !containsPair(rustArgs, "--memory", "512m") {
		t.Errorf("expected rust memory override 512m, got %v", rustArgs)
	}
	kotlinArgs, err := r.dockerArgs("kotlin", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs kotlin: %v", err)
	}
	if !containsPair(kotlinArgs, "--memory", "1024m") {
		t.Errorf("expected kotlin memory override 1024m, got %v", kotlinArgs)
	}
	csharpArgs, err := r.dockerArgs("csharp", "bs-test")
	if err != nil {
		t.Fatalf("dockerArgs csharp: %v", err)
	}
	if !containsPair(csharpArgs, "--memory", "512m") {
		t.Errorf("expected csharp memory override 512m, got %v", csharpArgs)
	}
}

func TestDockerArgsNewLanguageCommands(t *testing.T) {
	r := NewDockerRunner(DockerOptions{ImagePrefix: "test-runner-"})
	cases := []struct {
		language string
		image    string
		script   string
	}{
		{"rust", "test-runner-rust:latest", "/tmp/build/main.rs"},
		{"kotlin", "test-runner-kotlin:latest", "/tmp/build/Main.kt"},
		{"csharp", "test-runner-csharp:latest", "/tmp/build/main.cs"},
	}
	for _, tc := range cases {
		args, err := r.dockerArgs(tc.language, "bs-test")
		if err != nil {
			t.Fatalf("dockerArgs %s: %v", tc.language, err)
		}
		if !slices.Contains(args, tc.image) {
			t.Errorf("expected image %s for %s, got %v", tc.image, tc.language, args)
		}
		if !strings.Contains(args[len(args)-1], tc.script) {
			t.Errorf("expected script writing %s for %s, got %v", tc.script, tc.language, args)
		}
	}
	kotlinArgs, _ := r.dockerArgs("kotlin", "bs-test")
	if !containsPair(kotlinArgs, "-e", "JAVA_OPTS=-Xmx512m") {
		t.Errorf("expected kotlin JAVA_OPTS env, got %v", kotlinArgs)
	}
}

func TestDockerLanguageSpecsComplete(t *testing.T) {
	for _, lang := range SupportedLanguages {
		spec, ok := dockerLanguages[lang.ID]
		if !ok {
			t.Errorf("missing docker spec for %s", lang.ID)
			continue
		}
		if len(spec.command) == 0 {
			t.Errorf("incomplete docker spec for %s: %+v", lang.ID, spec)
		}
		if _, err := (NewDockerRunner(DockerOptions{})).dockerArgs(lang.ID, "bs-test"); err != nil {
			t.Errorf("dockerArgs(%s) failed: %v", lang.ID, err)
		}
	}
	if _, err := (NewDockerRunner(DockerOptions{})).dockerArgs("cobol", "bs-test"); err == nil {
		t.Errorf("expected error for unsupported docker language")
	}
}

func TestDockerRunnerAvailabilityShape(t *testing.T) {
	available := NewDockerRunner(DockerOptions{}).Available()
	for _, lang := range SupportedLanguages {
		if _, ok := available[lang.ID]; !ok {
			t.Errorf("language %q missing from DockerRunner availability map", lang.ID)
		}
	}
}

// TestDockerRunnerRunsJavaScript exercises the real sandbox when the runner image is present.
func TestDockerRunnerRunsJavaScript(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	r := NewDockerRunner(DockerOptions{})
	if !r.imageExists("javascript") {
		t.Skip("baldsquad-runner-javascript:latest image not built")
	}
	res, err := r.Run(context.Background(), Request{Language: "javascript", Code: `console.log("hello docker runner")`, Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("docker run: %v", err)
	}
	if res.Status != "success" || res.Stdout != "hello docker runner\n" {
		t.Fatalf("unexpected docker run result: %+v", res)
	}
	res, err = r.Run(context.Background(), Request{Language: "javascript", Code: `while (true) {}`, Timeout: 1500 * time.Millisecond})
	if err != nil {
		t.Fatalf("docker timeout run: %v", err)
	}
	if res.Status != "timeout" {
		t.Fatalf("expected timeout from sandbox, got %+v", res)
	}
}

// TestDockerRunnerRunsGo exercises the compile-inside-sandbox path for compiled languages.
func TestDockerRunnerRunsGo(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	r := NewDockerRunner(DockerOptions{})
	if !r.imageExists("go") {
		t.Skip("baldsquad-runner-go:latest image not built")
	}
	code := "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hello go sandbox\") }\n"
	res, err := r.Run(context.Background(), Request{Language: "golang", Code: code, Timeout: 45 * time.Second})
	if err != nil {
		t.Fatalf("docker run go: %v", err)
	}
	if res.Status != "success" || res.Stdout != "hello go sandbox\n" {
		t.Fatalf("unexpected go sandbox result: %+v", res)
	}
	if res.Language != "go" {
		t.Fatalf("expected normalized language go, got %q", res.Language)
	}
}

// TestDockerRunnerRunsNewLanguages exercises Rust, Kotlin and C# sandbox images when built.
func TestDockerRunnerRunsNewLanguages(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	cases := []struct {
		language string
		code     string
		want     string
		timeout  time.Duration
	}{
		{"rust", "fn main() {\n    println!(\"hello rust sandbox\");\n}\n", "hello rust sandbox\n", 45 * time.Second},
		{"kotlin", "fun main() {\n    println(\"hello kotlin sandbox\")\n}\n", "hello kotlin sandbox\n", 60 * time.Second},
		{"csharp", "using System;\nclass Program {\n    static void Main() { Console.WriteLine(\"hello csharp sandbox\"); }\n}\n", "hello csharp sandbox\n", 45 * time.Second},
	}
	r := NewDockerRunner(DockerOptions{})
	for _, tc := range cases {
		tc := tc
		t.Run(tc.language, func(t *testing.T) {
			if !r.imageExists(tc.language) {
				t.Skip("baldsquad-runner-" + tc.language + ":latest image not built")
			}
			res, err := r.Run(context.Background(), Request{Language: tc.language, Code: tc.code, Timeout: tc.timeout})
			if err != nil {
				t.Fatalf("docker run %s: %v", tc.language, err)
			}
			if res.Status != "success" || res.Stdout != tc.want {
				t.Fatalf("unexpected %s sandbox result: %+v", tc.language, res)
			}
		})
	}
}

func containsPair(args []string, flag, value string) bool {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}
