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
		"NAME        DESCRIPTION",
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
		"list",
		"info <name>",
		"up <name> [--version v]",
		"down <name>",
		"logs <name>",
		"devbox service up postgres --version 16",
	}
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Fatalf("expected service help output to contain %q, got %q", text, output)
		}
	}
	if strings.Contains(output, "render") {
		t.Fatalf("expected service help to hide render, got %q", output)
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

func TestRunServiceRenderIsNotPublic(t *testing.T) {
	app := New()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := app.Run([]string{"service", "render", "postgres"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for internal render command")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unknown service subcommand: render") {
		t.Fatalf("expected unknown render subcommand in stderr, got %q", stderr.String())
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

func (f *fakeServiceRunner) Doctor(ctx context.Context) error {
	f.action = "doctor"
	return f.err
}
