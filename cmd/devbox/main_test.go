package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRunReturnsZeroForKnownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "devbox ") {
		t.Fatalf("expected version output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunReturnsOneForUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"unknown"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown command: unknown") {
		t.Fatalf("expected unknown command in stderr, got %q", stderr.String())
	}
}

func TestMainInvokesRunAndExits(t *testing.T) {
	if os.Getenv("DEVBOX_TEST_MAIN") == "1" {
		os.Args = []string{"devbox", "version"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestMainInvokesRunAndExits")
	cmd.Env = append(os.Environ(), "DEVBOX_TEST_MAIN=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() != 0 {
			t.Fatalf("expected zero exit code, got %d with output %q", exitErr.ExitCode(), string(output))
		}
	}
	if !strings.Contains(string(output), "devbox ") {
		t.Fatalf("expected version output, got %q", string(output))
	}
}
