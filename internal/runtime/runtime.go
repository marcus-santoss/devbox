package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"devbox/internal/catalog"
	compose "devbox/internal/render/compose"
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
	Compose       ComposeRunner
	Runner        CommandRunner
	PortChecker   PortChecker
}

// Result describes a runtime execution.
type Result struct {
	Workspace    string
	ComposeFile  string
	MetadataFile string
}

// ExecutionMetadata describes the last rendered Service execution.
type ExecutionMetadata struct {
	ServiceName string `json:"serviceName"`
	Image       string `json:"image"`
	Target      string `json:"target"`
	UpdatedAt   string `json:"updatedAt"`
}

// ComposeRunner wraps Docker Compose behavior used by the runtime.
type ComposeRunner interface {
	CheckAvailable(ctx context.Context) error
	CheckDaemon(ctx context.Context) error
	Up(ctx context.Context, workspace string, composeFile string) error
	Down(ctx context.Context, workspace string, composeFile string) error
	Logs(ctx context.Context, workspace string, composeFile string) error
	Status(ctx context.Context, workspace string, composeFile string) error
}

// PortChecker verifies whether a local port can be used.
type PortChecker interface {
	Check(published int) error
}

// PortCheckerFunc adapts a function to PortChecker.
type PortCheckerFunc func(published int) error

// Check executes the adapted port check.
func (fn PortCheckerFunc) Check(published int) error {
	return fn(published)
}

// DockerCompose is the internal Docker Compose wrapper.
type DockerCompose struct {
	Runner   CommandRunner
	LookPath func(file string) (string, error)
}

// NewDefaultExecutor creates the local Docker Compose executor.
func NewDefaultExecutor() *Executor {
	compose := NewDockerCompose(OSRunner{})
	return &Executor{
		WorkspaceRoot: defaultWorkspaceRoot(),
		Compose:       compose,
		Runner:        compose.Runner,
		PortChecker:   TCPPortChecker{},
	}
}

// Up renders a Service into a workspace and starts it with Docker Compose.
func (e *Executor) Up(ctx context.Context, service catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}

	if err := composeRunner.CheckAvailable(ctx); err != nil {
		return Result{}, err
	}
	if err := composeRunner.CheckDaemon(ctx); err != nil {
		return Result{}, err
	}
	if err := e.checkPorts(service); err != nil {
		return Result{}, err
	}

	workspace, composeFile, metadataFile := e.servicePaths(service)
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return Result{}, fmt.Errorf("failed to create service workspace %s: %w", workspace, err)
	}
	if err := os.WriteFile(composeFile, []byte(compose.RenderService(service)), 0o644); err != nil {
		return Result{}, fmt.Errorf("failed to write compose file %s: %w", composeFile, err)
	}
	if err := writeMetadata(metadataFile, service); err != nil {
		return Result{}, err
	}

	if err := composeRunner.Up(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// UpStack renders a Stack into a workspace and starts it with Docker Compose.
func (e *Executor) UpStack(ctx context.Context, stack catalog.Stack, services []catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}
	if err := composeRunner.CheckAvailable(ctx); err != nil {
		return Result{}, err
	}
	if err := composeRunner.CheckDaemon(ctx); err != nil {
		return Result{}, err
	}
	for _, service := range services {
		if err := e.checkPorts(service); err != nil {
			return Result{}, err
		}
	}

	workspace, composeFile, metadataFile := e.stackPaths(stack)
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return Result{}, fmt.Errorf("failed to create stack workspace %s: %w", workspace, err)
	}
	if err := os.WriteFile(composeFile, []byte(compose.RenderStack(services)), 0o644); err != nil {
		return Result{}, fmt.Errorf("failed to write compose file %s: %w", composeFile, err)
	}
	if err := writeStackMetadata(metadataFile, stack, services); err != nil {
		return Result{}, err
	}
	if err := composeRunner.Up(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}
	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// UpArchitecture renders an Architecture into a workspace and starts it with Docker Compose.
func (e *Executor) UpArchitecture(ctx context.Context, architecture catalog.Architecture, profile string, stacks []catalog.Stack, services []catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}
	if err := composeRunner.CheckAvailable(ctx); err != nil {
		return Result{}, err
	}
	if err := composeRunner.CheckDaemon(ctx); err != nil {
		return Result{}, err
	}
	for _, service := range services {
		if err := e.checkPorts(service); err != nil {
			return Result{}, err
		}
	}

	workspace, composeFile, metadataFile, readmeFile, diagramFile := e.architecturePaths(architecture)
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return Result{}, fmt.Errorf("failed to create architecture workspace %s: %w", workspace, err)
	}
	if err := os.WriteFile(composeFile, []byte(compose.RenderArchitecture(services)), 0o644); err != nil {
		return Result{}, fmt.Errorf("failed to write compose file %s: %w", composeFile, err)
	}
	if err := writeArchitectureMetadata(metadataFile, architecture, profile, stacks, services); err != nil {
		return Result{}, err
	}
	if err := writeArchitectureReadme(readmeFile, architecture, profile, stacks, services); err != nil {
		return Result{}, err
	}
	if err := writeArchitectureDiagram(diagramFile, architecture, stacks, services); err != nil {
		return Result{}, err
	}
	if err := composeRunner.Up(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}
	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// Down stops a Service workspace with Docker Compose.
func (e *Executor) Down(ctx context.Context, service catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}

	workspace, composeFile, metadataFile := e.servicePaths(service)
	if err := requireComposeFile(composeFile); err != nil {
		return Result{}, err
	}

	if err := composeRunner.Down(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// DownStack stops a Stack workspace with Docker Compose.
func (e *Executor) DownStack(ctx context.Context, stack catalog.Stack) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}
	workspace, composeFile, metadataFile := e.stackPaths(stack)
	if err := requireComposeFile(composeFile); err != nil {
		return Result{}, err
	}
	if err := composeRunner.Down(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}
	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// DownArchitecture stops an Architecture workspace with Docker Compose.
func (e *Executor) DownArchitecture(ctx context.Context, architecture catalog.Architecture) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}
	workspace, composeFile, metadataFile, _, _ := e.architecturePaths(architecture)
	if err := requireComposeFile(composeFile); err != nil {
		return Result{}, err
	}
	if err := composeRunner.Down(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}
	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// Logs follows logs for a Service workspace with Docker Compose.
func (e *Executor) Logs(ctx context.Context, service catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}

	workspace, composeFile, metadataFile := e.servicePaths(service)
	if err := requireComposeFile(composeFile); err != nil {
		return Result{}, err
	}

	if err := composeRunner.Logs(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// Status prints Docker Compose status for a Service workspace.
func (e *Executor) Status(ctx context.Context, service catalog.Service) (Result, error) {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return Result{}, err
	}

	workspace, composeFile, metadataFile := e.servicePaths(service)
	if err := requireComposeFile(composeFile); err != nil {
		return Result{}, err
	}

	if err := composeRunner.Status(ctx, workspace, composeFile); err != nil {
		return Result{}, err
	}

	return Result{Workspace: workspace, ComposeFile: composeFile, MetadataFile: metadataFile}, nil
}

// Restart recreates a Service workspace using Docker Compose.
func (e *Executor) Restart(ctx context.Context, service catalog.Service) (Result, error) {
	if _, err := e.Down(ctx, service); err != nil {
		return Result{}, err
	}
	return e.Up(ctx, service)
}

// Doctor checks whether the local runtime dependencies are available.
func (e *Executor) Doctor(ctx context.Context) error {
	composeRunner, err := e.composeRunner()
	if err != nil {
		return err
	}
	if err := composeRunner.CheckAvailable(ctx); err != nil {
		return err
	}
	return composeRunner.CheckDaemon(ctx)
}

func (e *Executor) servicePaths(service catalog.Service) (string, string, string) {
	workspace := filepath.Join(e.WorkspaceRoot, "services", service.Metadata.Name)
	return workspace, filepath.Join(workspace, "docker-compose.yml"), filepath.Join(workspace, "metadata.json")
}

func (e *Executor) stackPaths(stack catalog.Stack) (string, string, string) {
	workspace := filepath.Join(e.WorkspaceRoot, "stacks", stack.Metadata.Name)
	return workspace, filepath.Join(workspace, "docker-compose.yml"), filepath.Join(workspace, "metadata.json")
}

func (e *Executor) architecturePaths(architecture catalog.Architecture) (string, string, string, string, string) {
	workspace := filepath.Join(e.WorkspaceRoot, "architectures", architecture.Metadata.Name)
	return workspace,
		filepath.Join(workspace, "docker-compose.yml"),
		filepath.Join(workspace, "metadata.json"),
		filepath.Join(workspace, "README.md"),
		filepath.Join(workspace, "graph.mmd")
}

func (e *Executor) composeRunner() (ComposeRunner, error) {
	if e.Compose != nil {
		return e.Compose, nil
	}
	if e.Runner != nil {
		return NewDockerCompose(e.Runner), nil
	}
	return nil, errors.New("service runtime is not configured")
}

func (e *Executor) checkPorts(service catalog.Service) error {
	if e.PortChecker == nil {
		return nil
	}
	for _, port := range service.Spec.Ports {
		if err := e.PortChecker.Check(port.Published); err != nil {
			return fmt.Errorf("port %d is not available for service %s: %w", port.Published, service.Metadata.Name, err)
		}
	}
	return nil
}

func requireComposeFile(composeFile string) error {
	if _, err := os.Stat(composeFile); err != nil {
		return fmt.Errorf("compose file not found at %s; run up first", composeFile)
	}
	return nil
}

func writeMetadata(path string, service catalog.Service) error {
	metadata := ExecutionMetadata{
		ServiceName: service.Metadata.Name,
		Image:       service.Spec.Image,
		Target:      "local",
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	contents, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("failed to write execution metadata %s: %w", path, err)
	}
	return nil
}

func writeStackMetadata(path string, stack catalog.Stack, services []catalog.Service) error {
	serviceNames := make([]string, 0, len(services))
	for _, service := range services {
		serviceNames = append(serviceNames, service.Metadata.Name)
	}
	metadata := struct {
		StackName string   `json:"stackName"`
		Services  []string `json:"services"`
		Target    string   `json:"target"`
		UpdatedAt string   `json:"updatedAt"`
	}{
		StackName: stack.Metadata.Name,
		Services:  serviceNames,
		Target:    "local",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	contents, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("failed to write execution metadata %s: %w", path, err)
	}
	return nil
}

func writeArchitectureMetadata(path string, architecture catalog.Architecture, profile string, stacks []catalog.Stack, services []catalog.Service) error {
	stackNames := make([]string, 0, len(stacks))
	for _, stack := range stacks {
		stackNames = append(stackNames, stack.Metadata.Name)
	}
	serviceNames := make([]string, 0, len(services))
	for _, service := range services {
		serviceNames = append(serviceNames, service.Metadata.Name)
	}
	metadata := struct {
		ArchitectureName string   `json:"architectureName"`
		Profile          string   `json:"profile,omitempty"`
		Stacks           []string `json:"stacks"`
		Services         []string `json:"services"`
		Target           string   `json:"target"`
		UpdatedAt        string   `json:"updatedAt"`
	}{
		ArchitectureName: architecture.Metadata.Name,
		Profile:          profile,
		Stacks:           stackNames,
		Services:         serviceNames,
		Target:           "local",
		UpdatedAt:        time.Now().UTC().Format(time.RFC3339),
	}
	contents, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("failed to write execution metadata %s: %w", path, err)
	}
	return nil
}

func writeArchitectureReadme(path string, architecture catalog.Architecture, profile string, stacks []catalog.Stack, services []catalog.Service) error {
	var b strings.Builder
	b.WriteString("# DevBox Architecture Workspace\n\n")
	b.WriteString(fmt.Sprintf("Architecture: %s\n", architecture.Metadata.Name))
	if profile != "" {
		b.WriteString(fmt.Sprintf("Profile: %s\n", profile))
	}
	b.WriteString("Target: local\n\n")
	b.WriteString("Stacks:\n")
	for _, stack := range stacks {
		b.WriteString(fmt.Sprintf("- %s\n", stack.Metadata.Name))
	}
	b.WriteString("\nServices:\n")
	for _, service := range services {
		b.WriteString(fmt.Sprintf("- %s\n", service.Metadata.Name))
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeArchitectureDiagram(path string, architecture catalog.Architecture, stacks []catalog.Stack, services []catalog.Service) error {
	var b strings.Builder
	b.WriteString("graph TD\n")
	b.WriteString(fmt.Sprintf("  architecture[%q]\n", "Architecture: "+architecture.Metadata.Name))
	for _, stack := range stacks {
		stackNode := "stack_" + sanitizeNodeID(stack.Metadata.Name)
		b.WriteString(fmt.Sprintf("  %s[%q]\n", stackNode, "Stack: "+stack.Metadata.Name))
		b.WriteString(fmt.Sprintf("  architecture --> %s\n", stackNode))
		for _, serviceEntry := range stack.Spec.Services {
			serviceNode := "service_" + sanitizeNodeID(serviceEntry.Name)
			b.WriteString(fmt.Sprintf("  %s[%q]\n", serviceNode, "Service: "+serviceEntry.Name))
			b.WriteString(fmt.Sprintf("  %s --> %s\n", stackNode, serviceNode))
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func sanitizeNodeID(value string) string {
	value = strings.ReplaceAll(value, "-", "_")
	value = strings.ReplaceAll(value, ".", "_")
	return value
}

// NewDockerCompose creates a Docker Compose wrapper.
func NewDockerCompose(runner CommandRunner) *DockerCompose {
	return &DockerCompose{
		Runner:   runner,
		LookPath: exec.LookPath,
	}
}

// CheckAvailable verifies Docker and Docker Compose are available.
func (d *DockerCompose) CheckAvailable(ctx context.Context) error {
	if d.Runner == nil {
		return errors.New("docker compose runner is not configured")
	}
	lookPath := d.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	if _, err := lookPath("docker"); err != nil {
		return fmt.Errorf("docker executable not found; install Docker before running DevBox Services")
	}
	if err := d.Runner.Run(ctx, "", "docker", "compose", "version"); err != nil {
		return fmt.Errorf("docker compose is not available; install Docker Compose v2: %w", err)
	}
	return nil
}

// CheckDaemon verifies the Docker daemon is reachable.
func (d *DockerCompose) CheckDaemon(ctx context.Context) error {
	if d.Runner == nil {
		return errors.New("docker compose runner is not configured")
	}
	if err := d.Runner.Run(ctx, "", "docker", "info"); err != nil {
		return fmt.Errorf("docker daemon is not running or not reachable: %w", err)
	}
	return nil
}

// Up starts a Compose workspace.
func (d *DockerCompose) Up(ctx context.Context, workspace string, composeFile string) error {
	if err := d.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "up", "-d"); err != nil {
		return fmt.Errorf("docker compose up failed: %w", err)
	}
	return nil
}

// Down stops a Compose workspace.
func (d *DockerCompose) Down(ctx context.Context, workspace string, composeFile string) error {
	if err := d.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "down", "-t0"); err != nil {
		return fmt.Errorf("docker compose down failed: %w", err)
	}
	return nil
}

// Logs follows logs for a Compose workspace.
func (d *DockerCompose) Logs(ctx context.Context, workspace string, composeFile string) error {
	if err := d.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "logs", "-f"); err != nil {
		return fmt.Errorf("docker compose logs failed: %w", err)
	}
	return nil
}

// Status prints status for a Compose workspace.
func (d *DockerCompose) Status(ctx context.Context, workspace string, composeFile string) error {
	if err := d.Runner.Run(ctx, workspace, "docker", "compose", "-f", composeFile, "ps"); err != nil {
		return fmt.Errorf("docker compose ps failed: %w", err)
	}
	return nil
}

// TCPPortChecker checks whether localhost TCP ports are available.
type TCPPortChecker struct{}

// Check verifies a published port can be bound locally.
func (TCPPortChecker) Check(published int) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", published))
	if err != nil {
		return err
	}
	return listener.Close()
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
