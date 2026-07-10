package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"devbox/internal/catalog"
	localruntime "devbox/internal/runtime"
	"devbox/internal/version"
)

func TestRunDefaultsToHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run(nil, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Usage:") {
		t.Fatalf("expected help output to contain Usage, got %q", output)
	}
	if !strings.Contains(output, "Architecture -> Stack -> Service") {
		t.Fatalf("expected help output to describe the public model, got %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunHelpCommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if !strings.Contains(stdout.String(), "Available commands:") {
		t.Fatalf("expected available commands in help output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunHelpAlias(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"--help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if !strings.Contains(stdout.String(), "help") {
		t.Fatalf("expected help command in output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunVersionCommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"version"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	want := "devbox " + version.Version + "\n"
	if stdout.String() != want {
		t.Fatalf("version output mismatch: want %q, got %q", want, stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunVersionAlias(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"--version"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	want := "devbox " + version.Version + "\n"
	if stdout.String() != want {
		t.Fatalf("version output mismatch: want %q, got %q", want, stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"unknown"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown command")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown command: unknown") {
		t.Fatalf("expected unknown command in stderr, got %q", stderr.String())
	}
}

func TestRunServiceList(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "list"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := stdout.String()
	expected := []string{
		"Services (",
		"NAME",
		"-----------",
		"minio",
		"mongodb",
		"nginx",
		"postgres",
		"valkey",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service list output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceDefaultsToServiceHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := stdout.String()
	expected := []string{
		"DevBox Service commands",
		"devbox service <subcommand>",
		"devbox service up postgres --version 16",
		"--image postgres:16",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service help output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := stdout.String()
	expected := []string{
		"DevBox Service commands",
		"devbox service <subcommand>",
		"render <name>",
		"list",
		"info <name>",
		"up <name> [options]",
		"down <name>",
		"logs <name>",
		"devbox service up postgres --version 16",
		"--env POSTGRES_DB:demo",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service help output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceInfo(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "info", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := stdout.String()
	expected := []string{
		"Name: postgres",
		"Description: PostgreSQL database",
		"Image: postgres:17",
		"Ports:",
		"5432:5432",
		"Environment:",
		"POSTGRES_PASSWORD",
		"POSTGRES_USER",
		"Volumes:",
		"postgres_data:/var/lib/postgresql/data",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service info output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceInfoWithoutName(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "info"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service info requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceInfoNotFound(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "info", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service not found: missing") {
		t.Fatalf("expected missing service in stderr, got %q", stderr.String())
	}
}

func TestRunServiceRender(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "render", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"services:", "  postgres:", "image: postgres:17"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service render output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceRenderWithoutName(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "render"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service render requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUp(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "up", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.service.Metadata.Name != "postgres" {
		t.Fatalf("runner service mismatch: got %q", runner.service.Metadata.Name)
	}
	if runner.service.Spec.Image != "postgres:17" {
		t.Fatalf("runner service image mismatch: got %q", runner.service.Spec.Image)
	}
	output := stdout.String()
	expected := []string{
		"Service postgres started",
		"Workspace: /tmp/devbox/services/postgres",
		"Compose file: /tmp/devbox/services/postgres/docker-compose.yml",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service up output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpWithVersionOverride(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "up", "postgres", "--version", "16"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.service.Metadata.Name != "postgres" {
		t.Fatalf("runner service mismatch: got %q", runner.service.Metadata.Name)
	}
	if runner.service.Spec.Image != "postgres:16" {
		t.Fatalf("runner service image mismatch: got %q", runner.service.Spec.Image)
	}
	output := stdout.String()
	expected := []string{
		"Service postgres started",
		"Version: 16",
		"Workspace: /tmp/devbox/services/postgres",
		"Compose file: /tmp/devbox/services/postgres/docker-compose.yml",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service up output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpWithExplicitOverrides(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{
		"service", "up", "postgres",
		"--image", "postgres:15",
		"--target-port", "5432",
		"--published-port", "55432",
		"--volume", "$PWD/data:/var/lib/postgresql/data",
		"--env", "POSTGRES_DB:airflow",
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if runner.service.Spec.Image != "postgres:15" {
		t.Fatalf("image mismatch: got %q", runner.service.Spec.Image)
	}
	if len(runner.service.Spec.Ports) != 1 || runner.service.Spec.Ports[0].Published != 55432 {
		t.Fatalf("ports mismatch: %#v", runner.service.Spec.Ports)
	}
	if len(runner.service.Spec.Volumes) != 1 || runner.service.Spec.Volumes[0].LocalPath != "$PWD/data" {
		t.Fatalf("volumes mismatch: %#v", runner.service.Spec.Volumes)
	}
	if got := runner.service.Spec.Env["POSTGRES_DB"]; got != "airflow" {
		t.Fatalf("env mismatch: got %q", got)
	}
}

func TestRunServiceUpWithoutName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service up requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpVersionRequiresValue(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--version"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing version")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service up --version requires a version") {
		t.Fatalf("expected missing version in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRejectsUnknownOption(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--detach=false"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown option")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown service up option: --detach=false") {
		t.Fatalf("expected unknown option in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRejectsMismatchedPortPairs(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--target-port", "5432"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected mismatch error")
	}
	if !strings.Contains(stderr.String(), "service up requires matching --target-port and --published-port pairs") {
		t.Fatalf("expected port mismatch error, got %q", stderr.String())
	}
}

func TestRunServiceUpImageRequiresValue(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--image"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing image")
	}
	if !strings.Contains(stderr.String(), "service up --image requires an image") {
		t.Fatalf("expected image error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRejectsInvalidTargetPort(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--target-port", "abc"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected invalid target port error")
	}
	if !strings.Contains(stderr.String(), "service up --target-port requires a number") {
		t.Fatalf("expected target port error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRejectsInvalidVolumeMapping(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--volume", "broken"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected invalid volume error")
	}
	if !strings.Contains(stderr.String(), "service up --volume requires a source:target mapping") {
		t.Fatalf("expected volume error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRejectsInvalidEnvMapping(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres", "--env", "broken"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected invalid env error")
	}
	if !strings.Contains(stderr.String(), "service up --env requires a name:value mapping") {
		t.Fatalf("expected env error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpNotFound(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service not found: missing") {
		t.Fatalf("expected missing service in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUpRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "up", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to start service postgres: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceDown(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "down", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.service.Metadata.Name != "postgres" {
		t.Fatalf("runner service mismatch: got %q", runner.service.Metadata.Name)
	}
	output := stdout.String()
	expected := []string{
		"Service postgres stopped",
		"Workspace: /tmp/devbox/services/postgres",
		"Compose file: /tmp/devbox/services/postgres/docker-compose.yml",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service down output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceDownWithoutName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "down"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service down requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceDownNotFound(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "down", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service not found: missing") {
		t.Fatalf("expected missing service in stderr, got %q", stderr.String())
	}
}

func TestRunServiceDownRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "down", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to stop service postgres: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceLogs(t *testing.T) {
	runner := &fakeServiceRunner{}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "logs", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.service.Metadata.Name != "postgres" {
		t.Fatalf("runner service mismatch: got %q", runner.service.Metadata.Name)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceLogsWithoutName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "logs"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service logs requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceLogsNotFound(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "logs", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service not found: missing") {
		t.Fatalf("expected missing service in stderr, got %q", stderr.String())
	}
}

func TestRunServiceLogsRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "logs", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to read service logs postgres: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceStatus(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "status", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.action != "status" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	output := stdout.String()
	for _, text := range []string{
		"Service postgres status checked",
		"Workspace: /tmp/devbox/services/postgres",
		"Compose file: /tmp/devbox/services/postgres/docker-compose.yml",
	} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service status output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceStatusWithoutName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "status"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing service name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "service status requires a service name") {
		t.Fatalf("expected missing service name in stderr, got %q", stderr.String())
	}
}

func TestRunServiceStatusRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "status", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !strings.Contains(stderr.String(), "failed to read service status postgres: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceRestart(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/services/postgres",
			ComposeFile: "/tmp/devbox/services/postgres/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"service", "restart", "postgres"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.action != "restart" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	output := stdout.String()
	for _, text := range []string{
		"Service postgres restarted",
		"Workspace: /tmp/devbox/services/postgres",
		"Compose file: /tmp/devbox/services/postgres/docker-compose.yml",
	} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service restart output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunServiceRestartRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "restart", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !strings.Contains(stderr.String(), "failed to restart service postgres: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunDoctor(t *testing.T) {
	runner := &fakeServiceRunner{}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"doctor"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if runner.action != "doctor" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	output := stdout.String()
	for _, text := range []string{
		"DevBox doctor passed",
		"Docker and Docker Compose are available",
	} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected doctor output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunDoctorRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker missing")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"doctor"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected doctor error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "DevBox doctor failed: docker missing") {
		t.Fatalf("expected doctor error in stderr, got %q", stderr.String())
	}
}

func TestRunServiceUnknownSubcommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown service subcommand")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown service subcommand: missing") {
		t.Fatalf("expected unknown subcommand in stderr, got %q", stderr.String())
	}
}

func TestRunStackDefaultsToStackHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"DevBox Stack commands", "devbox stack <subcommand>", "devbox stack up keycloak"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected stack help output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunStackHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"list", "info <name>", "render <name>", "up <name>", "down <name>"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected stack help output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunStackUnknownSubcommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown stack subcommand")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown stack subcommand: missing") {
		t.Fatalf("expected unknown stack subcommand in stderr, got %q", stderr.String())
	}
}

func TestRunStackList(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "list"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"Stacks (", "NAME", "--------", "airflow", "druid", "flink", "openmetadata", "pinot", "pulsar", "trino"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected stack list output to contain %q, got %q", text, output)
		}
	}
}

func TestRunStackInfo(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "info", "keycloak"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"Name: keycloak", "Services:", "postgres", "keycloak"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected stack info output to contain %q, got %q", text, output)
		}
	}
}

func TestRunStackRender(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "render", "keycloak"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"services:", "  postgres:", "  keycloak:"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected stack render output to contain %q, got %q", text, output)
		}
	}
}

func TestRunStackRenderMissingName(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "render"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing stack name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "stack render requires a stack name") {
		t.Fatalf("expected missing stack name in stderr, got %q", stderr.String())
	}
}

func TestRunStackUp(t *testing.T) {
	runner := &fakeServiceRunner{result: localruntime.Result{Workspace: "/tmp/devbox/stacks/keycloak", ComposeFile: "/tmp/devbox/stacks/keycloak/docker-compose.yml"}}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "up", "keycloak"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if runner.action != "stack-up" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	if !strings.Contains(stdout.String(), "Stack keycloak started") {
		t.Fatalf("expected stack up output, got %q", stdout.String())
	}
}

func TestRunStackUpMissingName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "up"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing stack name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "stack up requires a stack name") {
		t.Fatalf("expected missing stack name in stderr, got %q", stderr.String())
	}
}

func TestRunStackUpRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "up", "keycloak"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to start stack keycloak: docker unavailable") {
		t.Fatalf("expected stack up runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunStackDown(t *testing.T) {
	runner := &fakeServiceRunner{result: localruntime.Result{Workspace: "/tmp/devbox/stacks/keycloak", ComposeFile: "/tmp/devbox/stacks/keycloak/docker-compose.yml"}}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"stack", "down", "keycloak"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if runner.action != "stack-down" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	if !strings.Contains(stdout.String(), "Stack keycloak stopped") {
		t.Fatalf("expected stack down output, got %q", stdout.String())
	}
}

func TestRunStackDownMissingName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "down"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing stack name")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "stack down requires a stack name") {
		t.Fatalf("expected missing stack name in stderr, got %q", stderr.String())
	}
}

func TestRunStackDownRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("compose failed")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "down", "keycloak"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to stop stack keycloak: compose failed") {
		t.Fatalf("expected stack down runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunStackMissingName(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "info"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing stack name")
	}
	if !strings.Contains(stderr.String(), "stack info requires a stack name") {
		t.Fatalf("expected missing stack name in stderr, got %q", stderr.String())
	}
}

func TestRunStackNotFound(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"stack", "info", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing stack")
	}
	if !strings.Contains(stderr.String(), "stack not found: missing") {
		t.Fatalf("expected missing stack in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureDefaultsToHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"DevBox Architecture commands", "devbox architecture <subcommand>", "devbox arch <subcommand>"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected architecture help output to contain %q, got %q", text, output)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureList(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "list"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "lakehouse") {
		t.Fatalf("expected architecture list output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureInfo(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "info", "lakehouse"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"Name: lakehouse", "Stacks:", "lakehouse", "Profiles:", "minimal"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected architecture info output to contain %q, got %q", text, output)
		}
	}
}

func TestRunArchitectureRender(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "render", "lakehouse"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	output := stdout.String()
	for _, text := range []string{"services:", "  minio:", "  trino-coordinator:", "  pyspark:"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected architecture render output to contain %q, got %q", text, output)
		}
	}
}

func TestRunArchitectureRenderWithProfile(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "render", "lakehouse", "--profile", "minimal"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "  minio:") {
		t.Fatalf("expected architecture render output, got %q", stdout.String())
	}
}

func TestRunArchitectureUp(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/architectures/lakehouse",
			ComposeFile: "/tmp/devbox/architectures/lakehouse/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "up", "lakehouse", "--target", "local"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if runner.action != "architecture-up" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	output := stdout.String()
	for _, text := range []string{"Architecture lakehouse started", "Target: local", "Workspace: /tmp/devbox/architectures/lakehouse"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected architecture up output to contain %q, got %q", text, output)
		}
	}
}

func TestRunArchitectureUpWithProfile(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/architectures/lakehouse",
			ComposeFile: "/tmp/devbox/architectures/lakehouse/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "up", "lakehouse", "--profile", "minimal"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Profile: minimal") {
		t.Fatalf("expected profile output, got %q", stdout.String())
	}
}

func TestRunArchitectureDown(t *testing.T) {
	runner := &fakeServiceRunner{
		result: localruntime.Result{
			Workspace:   "/tmp/devbox/architectures/lakehouse",
			ComposeFile: "/tmp/devbox/architectures/lakehouse/docker-compose.yml",
		},
	}
	app := NewWithServiceRunner(runner)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "down", "lakehouse"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if runner.action != "architecture-down" {
		t.Fatalf("runner action mismatch: got %q", runner.action)
	}
	output := stdout.String()
	for _, text := range []string{"Architecture lakehouse stopped", "Workspace: /tmp/devbox/architectures/lakehouse", "Compose file: /tmp/devbox/architectures/lakehouse/docker-compose.yml"} {
		if !strings.Contains(output, text) {
			t.Fatalf("expected architecture down output to contain %q, got %q", text, output)
		}
	}
}

func TestRunArchAlias(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"arch", "info", "lakehouse"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Name: lakehouse") {
		t.Fatalf("expected arch alias output, got %q", stdout.String())
	}
}

func TestRunArchitectureHelp(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"architecture", "help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	for _, text := range []string{"render <name> [--profile p]", "down <name>"} {
		if !strings.Contains(stdout.String(), text) {
			t.Fatalf("expected architecture help output to contain %q, got %q", text, stdout.String())
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureDownMissingName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "down"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing architecture name")
	}
	if !strings.Contains(stderr.String(), "architecture down requires an architecture name") {
		t.Fatalf("expected missing architecture name in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureDownRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("compose failed")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "down", "lakehouse"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !strings.Contains(stderr.String(), "failed to stop architecture lakehouse: compose failed") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureUnknownSubcommand(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown architecture subcommand")
	}
	if !strings.Contains(stderr.String(), "unknown architecture subcommand: missing") {
		t.Fatalf("expected unknown architecture subcommand in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureMissingName(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "info"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing architecture name")
	}
	if !strings.Contains(stderr.String(), "architecture info requires an architecture name") {
		t.Fatalf("expected missing architecture name in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureNotFound(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "info", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing architecture")
	}
	if !strings.Contains(stderr.String(), "architecture not found: missing") {
		t.Fatalf("expected missing architecture in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureUnknownProfile(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "render", "lakehouse", "--profile", "missing"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown architecture profile")
	}
	if !strings.Contains(stderr.String(), "failed to resolve architecture lakehouse: architecture profile not found: missing") {
		t.Fatalf("expected profile resolution error in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureRenderRejectsUnknownTarget(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "render", "lakehouse", "--target", "k8s"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for unknown target")
	}
	if !strings.Contains(stderr.String(), "unsupported architecture target: k8s") {
		t.Fatalf("expected target error in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureRenderMissingProfileValue(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "render", "lakehouse", "--profile"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing profile")
	}
	if !strings.Contains(stderr.String(), "architecture render --profile requires a profile") {
		t.Fatalf("expected missing profile error in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureUpMissingTargetValue(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "up", "lakehouse", "--target"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing target")
	}
	if !strings.Contains(stderr.String(), "architecture up --target requires a target") {
		t.Fatalf("expected missing target error in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureUpMissingName(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "up"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing architecture name")
	}
	if !strings.Contains(stderr.String(), "architecture up requires an architecture name") {
		t.Fatalf("expected missing architecture name in stderr, got %q", stderr.String())
	}
}

func TestRunArchitectureUpRuntimeError(t *testing.T) {
	app := NewWithServiceRunner(&fakeServiceRunner{err: errors.New("docker unavailable")})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"architecture", "up", "lakehouse"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !strings.Contains(stderr.String(), "failed to start architecture lakehouse: docker unavailable") {
		t.Fatalf("expected runtime error in stderr, got %q", stderr.String())
	}
}

func TestImageWithVersionAddsTagWhenImageHasNoTag(t *testing.T) {
	got := imageWithVersion("redis", "7")
	if got != "redis:7" {
		t.Fatalf("imageWithVersion mismatch: got %q", got)
	}
}

func TestParseVolumeOverrideNamedVolume(t *testing.T) {
	volume, err := parseVolumeOverride("postgres_data:/var/lib/postgresql/data")
	if err != nil {
		t.Fatalf("parseVolumeOverride returned error: %v", err)
	}
	if volume.Name != "postgres_data" || volume.Target != "/var/lib/postgresql/data" {
		t.Fatalf("volume mismatch: %#v", volume)
	}
}

func TestParseVolumeOverrideRejectsInvalidMapping(t *testing.T) {
	if _, err := parseVolumeOverride("broken"); err == nil {
		t.Fatal("expected invalid volume mapping error")
	}
}

func TestParseEnvOverrideRejectsInvalidMapping(t *testing.T) {
	if _, err := parseEnvOverride("broken"); err == nil {
		t.Fatal("expected invalid env mapping error")
	}
}

func TestParseCLIIntFlagRejectsInvalidNumber(t *testing.T) {
	if _, err := parseCLIIntFlag("service up --target-port", []string{"service", "up", "postgres", "abc"}, 2); err == nil {
		t.Fatal("expected invalid number error")
	}
}

func TestServiceUpOptionsOverridesBuildsPorts(t *testing.T) {
	overrides, err := serviceUpOptions{
		image:          "postgres:16",
		targetPorts:    []int{5432},
		publishedPorts: []int{55432},
		env:            []catalog.EnvVar{{Name: "POSTGRES_DB", Value: "app"}},
	}.overrides()
	if err != nil {
		t.Fatalf("overrides returned error: %v", err)
	}
	if overrides.Image != "postgres:16" || len(overrides.Ports) != 1 || overrides.Ports[0].Published != 55432 {
		t.Fatalf("overrides mismatch: %#v", overrides)
	}
}

func TestRegisterCustomCommand(t *testing.T) {
	app := New()
	app.Register(Command{
		Name:    "doctor",
		Summary: "Run diagnostics",
		Aliases: []string{"check"},
		Handler: func(ctx Context) error {
			_, err := ctx.Stdout.Write([]byte("ok\n"))
			return err
		},
	})

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := app.Run([]string{"check"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if stdout.String() != "ok\n" {
		t.Fatalf("custom command output mismatch: got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestHelpIncludesRegisteredCommand(t *testing.T) {
	app := New()
	app.Register(Command{
		Name:    "doctor",
		Summary: "Run diagnostics",
		Handler: func(ctx Context) error {
			return nil
		},
	})

	help := app.Help()
	if !strings.Contains(help, "doctor") {
		t.Fatalf("expected registered command in help, got %q", help)
	}
	if !strings.Contains(help, "Run diagnostics") {
		t.Fatalf("expected registered command summary in help, got %q", help)
	}
}

type fakeServiceRunner struct {
	service catalog.Service
	action  string
	result  localruntime.Result
	err     error
}

func (f *fakeServiceRunner) Up(ctx context.Context, service catalog.Service) (localruntime.Result, error) {
	f.action = "up"
	f.service = service
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) Down(ctx context.Context, service catalog.Service) (localruntime.Result, error) {
	f.action = "down"
	f.service = service
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) Logs(ctx context.Context, service catalog.Service) (localruntime.Result, error) {
	f.action = "logs"
	f.service = service
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) Status(ctx context.Context, service catalog.Service) (localruntime.Result, error) {
	f.action = "status"
	f.service = service
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) Restart(ctx context.Context, service catalog.Service) (localruntime.Result, error) {
	f.action = "restart"
	f.service = service
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) UpStack(ctx context.Context, stack catalog.Stack, services []catalog.Service) (localruntime.Result, error) {
	f.action = "stack-up"
	if len(services) > 0 {
		f.service = services[0]
	}
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) DownStack(ctx context.Context, stack catalog.Stack) (localruntime.Result, error) {
	f.action = "stack-down"
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) UpArchitecture(ctx context.Context, architecture catalog.Architecture, profile string, stacks []catalog.Stack, services []catalog.Service) (localruntime.Result, error) {
	f.action = "architecture-up"
	if len(services) > 0 {
		f.service = services[0]
	}
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) DownArchitecture(ctx context.Context, architecture catalog.Architecture) (localruntime.Result, error) {
	f.action = "architecture-down"
	if f.err != nil {
		return localruntime.Result{}, f.err
	}
	return f.result, nil
}

func (f *fakeServiceRunner) Doctor(ctx context.Context) error {
	f.action = "doctor"
	return f.err
}
