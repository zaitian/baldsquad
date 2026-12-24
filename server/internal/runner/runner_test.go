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

func TestRunRejectsUnsupportedLanguage(t *testing.T) {
	if _, err := Run(context.Background(), "ruby", "puts 1", time.Second); err == nil {
		t.Fatalf("expected error for unsupported language")
	}
}

func TestRunJavaScriptSuccessAndTimeout(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	res, err := Run(context.Background(), "javascript", `console.log("hello runner")`, 5*time.Second)
	if err != nil {
		t.Fatalf("run js: %v", err)
	}
	if res.Status != "success" || res.Stdout != "hello runner\n" {
		t.Fatalf("unexpected js result: %+v", res)
	}

	res, err = Run(context.Background(), "javascript", `while (true) {}`, 300*time.Millisecond)
	if err != nil {
		t.Fatalf("run timeout: %v", err)
	}
	if res.Status != "timeout" {
		t.Fatalf("expected timeout status, got %+v", res)
	}
}
