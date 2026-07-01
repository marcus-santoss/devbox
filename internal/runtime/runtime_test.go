package runtime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"devbox/internal/catalog"
)

func TestExecutorUpWritesComposeAndRunsDockerCompose(t *testing.T) {
	service := testService()
	var gotDir string
	var gotName string
	var gotArgs []string

	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			gotDir = dir
			gotName = name
			gotArgs = append([]string(nil), args...)
			return nil
		}),
	}

	result, err := executor.Up(context.Background(), service)
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}

	wantWorkspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	wantComposeFile := filepath.Join(wantWorkspace, "docker-compose.yml")
	if result.Workspace != wantWorkspace {
		t.Fatalf("workspace mismatch: want %q, got %q", wantWorkspace, result.Workspace)
	}
	if result.ComposeFile != wantComposeFile {
		t.Fatalf("compose file mismatch: want %q, got %q", wantComposeFile, result.ComposeFile)
	}
	if gotDir != wantWorkspace {
		t.Fatalf("runner dir mismatch: want %q, got %q", wantWorkspace, gotDir)
	}
	if gotName != "docker" {
		t.Fatalf("runner command mismatch: want docker, got %q", gotName)
	}
	wantArgs := []string{"compose", "-f", wantComposeFile, "up", "-d"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("runner args mismatch: want %#v, got %#v", wantArgs, gotArgs)
	}

	contents, err := os.ReadFile(wantComposeFile)
	if err != nil {
		t.Fatalf("failed to read compose file: %v", err)
	}
	if string(contents) == "" {
		t.Fatal("expected compose file to be written")
	}
}

func TestExecutorUpUsesOSRunnerWhenRunnerIsNil(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
	}

	_, err := executor.Up(context.Background(), testService())
	if err == nil {
		t.Fatal("expected error for nil runner")
	}
}

func TestExecutorUpReturnsWorkspaceError(t *testing.T) {
	rootFile := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(rootFile, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("failed to create root file: %v", err)
	}

	executor := &Executor{
		WorkspaceRoot: rootFile,
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			t.Fatal("runner should not be called")
			return nil
		}),
	}

	if _, err := executor.Up(context.Background(), testService()); err == nil {
		t.Fatal("expected workspace error")
	}
}

func TestExecutorUpReturnsRunnerError(t *testing.T) {
	wantErr := errors.New("docker unavailable")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			return wantErr
		}),
	}

	if _, err := executor.Up(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected runner error %v, got %v", wantErr, err)
	}
}

func TestExecutorDownRunsDockerCompose(t *testing.T) {
	service := testService()
	var gotDir string
	var gotName string
	var gotArgs []string

	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			gotDir = dir
			gotName = name
			gotArgs = append([]string(nil), args...)
			return nil
		}),
	}

	workspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	composeFile := filepath.Join(workspace, "docker-compose.yml")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("failed to create workspace: %v", err)
	}
	if err := os.WriteFile(composeFile, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("failed to write compose file: %v", err)
	}

	result, err := executor.Down(context.Background(), service)
	if err != nil {
		t.Fatalf("Down returned error: %v", err)
	}

	if result.Workspace != workspace {
		t.Fatalf("workspace mismatch: want %q, got %q", workspace, result.Workspace)
	}
	if result.ComposeFile != composeFile {
		t.Fatalf("compose file mismatch: want %q, got %q", composeFile, result.ComposeFile)
	}
	if gotDir != workspace {
		t.Fatalf("runner dir mismatch: want %q, got %q", workspace, gotDir)
	}
	if gotName != "docker" {
		t.Fatalf("runner command mismatch: want docker, got %q", gotName)
	}
	wantArgs := []string{"compose", "-f", composeFile, "down", "-t0"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("runner args mismatch: want %#v, got %#v", wantArgs, gotArgs)
	}
}

func TestExecutorDownRequiresRunner(t *testing.T) {
	executor := &Executor{WorkspaceRoot: t.TempDir()}

	if _, err := executor.Down(context.Background(), testService()); err == nil {
		t.Fatal("expected error for nil runner")
	}
}

func TestExecutorDownReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			t.Fatal("runner should not be called")
			return nil
		}),
	}

	if _, err := executor.Down(context.Background(), testService()); err == nil {
		t.Fatal("expected missing compose file error")
	}
}

func TestExecutorDownReturnsRunnerError(t *testing.T) {
	wantErr := errors.New("docker unavailable")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			return wantErr
		}),
	}
	workspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("failed to create workspace: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "docker-compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("failed to write compose file: %v", err)
	}

	if _, err := executor.Down(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected runner error %v, got %v", wantErr, err)
	}
}

func TestExecutorLogsRunsDockerCompose(t *testing.T) {
	service := testService()
	var gotDir string
	var gotName string
	var gotArgs []string

	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			gotDir = dir
			gotName = name
			gotArgs = append([]string(nil), args...)
			return nil
		}),
	}
	workspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	composeFile := filepath.Join(workspace, "docker-compose.yml")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("failed to create workspace: %v", err)
	}
	if err := os.WriteFile(composeFile, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("failed to write compose file: %v", err)
	}

	result, err := executor.Logs(context.Background(), service)
	if err != nil {
		t.Fatalf("Logs returned error: %v", err)
	}

	if result.Workspace != workspace {
		t.Fatalf("workspace mismatch: want %q, got %q", workspace, result.Workspace)
	}
	if result.ComposeFile != composeFile {
		t.Fatalf("compose file mismatch: want %q, got %q", composeFile, result.ComposeFile)
	}
	if gotDir != workspace {
		t.Fatalf("runner dir mismatch: want %q, got %q", workspace, gotDir)
	}
	if gotName != "docker" {
		t.Fatalf("runner command mismatch: want docker, got %q", gotName)
	}
	wantArgs := []string{"compose", "-f", composeFile, "logs", "-f"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("runner args mismatch: want %#v, got %#v", wantArgs, gotArgs)
	}
}

func TestExecutorLogsRequiresRunner(t *testing.T) {
	executor := &Executor{WorkspaceRoot: t.TempDir()}

	if _, err := executor.Logs(context.Background(), testService()); err == nil {
		t.Fatal("expected error for nil runner")
	}
}

func TestExecutorLogsReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			t.Fatal("runner should not be called")
			return nil
		}),
	}

	if _, err := executor.Logs(context.Background(), testService()); err == nil {
		t.Fatal("expected missing compose file error")
	}
}

func TestExecutorLogsReturnsRunnerError(t *testing.T) {
	wantErr := errors.New("docker unavailable")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Runner: CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
			return wantErr
		}),
	}
	workspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("failed to create workspace: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "docker-compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("failed to write compose file: %v", err)
	}

	if _, err := executor.Logs(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected runner error %v, got %v", wantErr, err)
	}
}

func TestNewDefaultExecutor(t *testing.T) {
	executor := NewDefaultExecutor()
	if executor.WorkspaceRoot == "" {
		t.Fatal("expected workspace root")
	}
	if executor.Runner == nil {
		t.Fatal("expected default runner")
	}
}

func TestOSRunnerRun(t *testing.T) {
	if err := (OSRunner{}).Run(context.Background(), t.TempDir(), "true"); err != nil {
		t.Fatalf("expected true command to succeed: %v", err)
	}
}

func testService() catalog.Service {
	return catalog.Service{
		APIVersion: catalog.APIVersion,
		Kind:       "Service",
		Metadata: catalog.Metadata{
			Name:        "postgres",
			Description: "PostgreSQL database",
		},
		Spec: catalog.ServiceSpec{
			Image: "postgres:17",
		},
	}
}
