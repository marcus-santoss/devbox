package runtime

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"devbox/internal/catalog"
	"devbox/internal/render/compose"
)

// CommandRunner executes external commands.
type CommandRunner interface {
	Run(ctx context.Context, dir string, name string, args ...string) error
}

// CommandRunnerFunc adapts a function to CommandRunner.
type CommandRunnerFunc func(ctx context.Context, dir string, name string, args ...string) error

// Run executes the adapted command function.
func (fn CommandRunnerFunc) Run(ctx context.Context, dir string, name string, args ...string) error {
	return fn(ctx, dir, name, args...)
}

// Executor runs rendered Service artifacts locally.
type Executor struct {
	WorkspaceRoot string
	Runner        CommandRunner
}

// Result describes a runtime execution.
type Result struct {
	Workspace   string
	ComposeFile string
}

// NewDefaultExecutor creates the local Docker Compose executor.
func NewDefaultExecutor() *Executor {
	return &Executor{
		WorkspaceRoot: defaultWorkspaceRoot(),
		Runner:        OSRunner{},
	}
}

// Up renders a Service into a workspace and starts it with Docker Compose.
func (e *Executor) Up(ctx context.Context, service catalog.Service) (Result, error) {
	if e.Runner == nil {
		return Result{}, errors.New("runtime command runner is required")
	}

	workspace, composeFile := e.servicePaths(service)

	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(composeFile, []byte(compose.RenderService(service)), 0o644); err != nil {
		return Result{}, err
	}

	if err := e.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "up", "-d"); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile}, nil
}

// Down stops a Service workspace with Docker Compose.
func (e *Executor) Down(ctx context.Context, service catalog.Service) (Result, error) {
	if e.Runner == nil {
		return Result{}, errors.New("runtime command runner is required")
	}

	workspace, composeFile := e.servicePaths(service)
	if _, err := os.Stat(composeFile); err != nil {
		return Result{}, err
	}

	if err := e.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "down", "-t0"); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile}, nil
}

// Logs follows logs for a Service workspace with Docker Compose.
func (e *Executor) Logs(ctx context.Context, service catalog.Service) (Result, error) {
	if e.Runner == nil {
		return Result{}, errors.New("runtime command runner is required")
	}

	workspace, composeFile := e.servicePaths(service)
	if _, err := os.Stat(composeFile); err != nil {
		return Result{}, err
	}

	if err := e.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "logs", "-f"); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile}, nil
}

func (e *Executor) servicePaths(service catalog.Service) (string, string) {
	workspace := filepath.Join(e.WorkspaceRoot, "services", service.Metadata.Name)
	return workspace, filepath.Join(workspace, "docker-compose.yml")
}

// OSRunner executes commands using the host operating system.
type OSRunner struct{}

// Run executes a command in a working directory.
func (OSRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func defaultWorkspaceRoot() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".devbox", "workspaces")
	}
	return filepath.Join(home, ".devbox", "workspaces")
}
