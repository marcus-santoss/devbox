package cli

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"devbox/internal/catalog"
	"devbox/internal/render/compose"
	localruntime "devbox/internal/runtime"
	"devbox/internal/version"
)

// Handler executes a CLI command.
type Handler func(Context) error

// Context contains command execution dependencies.
type Context struct {
	Args   []string
	Stdout io.Writer
	Stderr io.Writer
}

// Command describes a top-level CLI command.
type Command struct {
	Name    string
	Summary string
	Aliases []string
	Handler Handler
}

type serviceRunner interface {
	Up(ctx context.Context, service catalog.Service) (localruntime.Result, error)
	Down(ctx context.Context, service catalog.Service) (localruntime.Result, error)
	Logs(ctx context.Context, service catalog.Service) (localruntime.Result, error)
	Status(ctx context.Context, service catalog.Service) (localruntime.Result, error)
	Restart(ctx context.Context, service catalog.Service) (localruntime.Result, error)
	UpStack(ctx context.Context, stack catalog.Stack, services []catalog.Service) (localruntime.Result, error)
	DownStack(ctx context.Context, stack catalog.Stack) (localruntime.Result, error)
	UpArchitecture(ctx context.Context, architecture catalog.Architecture, profile string, stacks []catalog.Stack, services []catalog.Service) (localruntime.Result, error)
	DownArchitecture(ctx context.Context, architecture catalog.Architecture) (localruntime.Result, error)
	Doctor(ctx context.Context) error
}

// App owns command registration and dispatch.
type App struct {
	commands      map[string]Command
	order         []string
	serviceRunner serviceRunner
}

// New creates a CLI application with the default command set.
func New() *App {
	return NewWithServiceRunner(localruntime.NewDefaultExecutor())
}

// NewWithServiceRunner creates a CLI application with an injected Service runtime.
func NewWithServiceRunner(runner serviceRunner) *App {
	app := &App{
		commands:      make(map[string]Command),
		serviceRunner: runner,
	}

	app.Register(Command{
		Name:    "help",
		Summary: "Show this help message",
		Aliases: []string{"-h", "--help"},
		Handler: func(ctx Context) error {
			_, err := fmt.Fprint(ctx.Stdout, app.Help())
			return err
		},
	})
	app.Register(Command{
		Name:    "version",
		Summary: "Show the DevBox version",
		Aliases: []string{"-v", "--version"},
		Handler: func(ctx Context) error {
			_, err := fmt.Fprintf(ctx.Stdout, "devbox %s\n", version.Version)
			return err
		},
	})
	app.Register(Command{
		Name:    "doctor",
		Summary: "Check local runtime dependencies",
		Handler: app.runDoctor,
	})
	app.Register(Command{
		Name:    "service",
		Summary: "Manage Services",
		Handler: app.runServiceCommand,
	})
	app.Register(Command{
		Name:    "stack",
		Summary: "Manage Stacks",
		Handler: app.runStackCommand,
	})
	app.Register(Command{
		Name:    "architecture",
		Summary: "Manage Architectures",
		Aliases: []string{"arch"},
		Handler: app.runArchitectureCommand,
	})

	return app
}

func (a *App) runStackCommand(ctx Context) error {
	if len(ctx.Args) == 0 {
		return runStackHelp(ctx)
	}
	switch ctx.Args[0] {
	case "help", "-h", "--help":
		return runStackHelp(ctx)
	case "list":
		return runStackList(ctx)
	case "info":
		return runStackInfo(ctx)
	case "render":
		return runStackRender(ctx)
	case "up":
		return a.runStackUp(ctx)
	case "down":
		return a.runStackDown(ctx)
	default:
		_, _ = fmt.Fprintf(ctx.Stderr, "unknown stack subcommand: %s\n", ctx.Args[0])
		return fmt.Errorf("unknown stack subcommand: %s", ctx.Args[0])
	}
}

func runStackHelp(ctx Context) error {
	_, err := fmt.Fprint(ctx.Stdout, stackHelp())
	return err
}

func (a *App) runArchitectureCommand(ctx Context) error {
	if len(ctx.Args) == 0 {
		return runArchitectureHelp(ctx)
	}
	switch ctx.Args[0] {
	case "help", "-h", "--help":
		return runArchitectureHelp(ctx)
	case "list":
		return runArchitectureList(ctx)
	case "info":
		return runArchitectureInfo(ctx)
	case "render":
		return runArchitectureRender(ctx)
	case "up":
		return a.runArchitectureUp(ctx)
	case "down":
		return a.runArchitectureDown(ctx)
	default:
		_, _ = fmt.Fprintf(ctx.Stderr, "unknown architecture subcommand: %s\n", ctx.Args[0])
		return fmt.Errorf("unknown architecture subcommand: %s", ctx.Args[0])
	}
}

func runArchitectureHelp(ctx Context) error {
	_, err := fmt.Fprint(ctx.Stdout, architectureHelp())
	return err
}

func architectureHelp() string {
	return `DevBox Architecture commands

Usage:
  devbox architecture <subcommand>
  devbox arch <subcommand>

Available subcommands:
  help                              Show Architecture command help
  list                              List available Architectures
  info <name>                       Show Architecture details, Stacks and profiles
  render <name> [--profile p]       Render an Architecture as Docker Compose YAML
  up <name> [--target local]        Start one Architecture locally
  down <name>                       Stop one local Architecture workspace

Examples:
  devbox architecture list
  devbox architecture info lakehouse
  devbox architecture render lakehouse
  devbox architecture up lakehouse --target local
  devbox architecture down lakehouse
  devbox arch up lakehouse --target local
`
}

func stackHelp() string {
	return `DevBox Stack commands

Usage:
  devbox stack <subcommand>

Available subcommands:
  help          Show Stack command help
  list          List available Stacks
  info <name>   Show Stack details and Services
  render <name> Render a Stack as Docker Compose YAML
  up <name>     Start one Stack locally
  down <name>   Stop one local Stack workspace

Examples:
  devbox stack list
  devbox stack info keycloak
  devbox stack render keycloak
  devbox stack up keycloak
  devbox stack down keycloak
`
}

// Register adds a command and its aliases to the application.
func (a *App) Register(command Command) {
	name := strings.TrimSpace(command.Name)
	if name == "" {
		return
	}
	command.Name = name
	a.commands[name] = command
	a.order = append(a.order, name)

	for _, alias := range command.Aliases {
		alias = strings.TrimSpace(alias)
		if alias != "" {
			a.commands[alias] = command
		}
	}
}

// Run executes a command using explicit streams to keep the CLI testable.
func (a *App) Run(args []string, stdout io.Writer, stderr io.Writer) error {
	commandName := "help"
	commandArgs := []string(nil)
	if len(args) > 0 {
		commandName = strings.TrimSpace(args[0])
		commandArgs = args[1:]
	}
	if commandName == "" {
		commandName = "help"
	}

	command, ok := a.commands[commandName]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown command: %s\n", commandName)
		return fmt.Errorf("unknown command: %s", commandName)
	}

	return command.Handler(Context{
		Args:   commandArgs,
		Stdout: stdout,
		Stderr: stderr,
	})
}

// Help returns deterministic top-level help output.
func (a *App) Help() string {
	names := append([]string(nil), a.order...)
	sort.Strings(names)

	var b strings.Builder
	b.WriteString("DevBox - local-first architecture provisioning\n\n")
	b.WriteString("Usage:\n")
	b.WriteString("  devbox <command>\n\n")
	b.WriteString("Available commands:\n")
	for _, name := range names {
		command := a.commands[name]
		b.WriteString(fmt.Sprintf("  %-8s %s\n", command.Name, command.Summary))
	}
	b.WriteString("\nCurrent public model:\n")
	b.WriteString("  Architecture -> Stack -> Service\n")
	return b.String()
}

func (a *App) runServiceCommand(ctx Context) error {
	if len(ctx.Args) == 0 {
		return runServiceHelp(ctx)
	}

	switch ctx.Args[0] {
	case "help", "-h", "--help":
		return runServiceHelp(ctx)
	case "list":
		return runServiceList(ctx)
	case "info":
		return runServiceInfo(ctx)
	case "render":
		return runServiceRender(ctx)
	case "up":
		return a.runServiceUp(ctx)
	case "down":
		return a.runServiceDown(ctx)
	case "logs":
		return a.runServiceLogs(ctx)
	case "status":
		return a.runServiceStatus(ctx)
	case "restart":
		return a.runServiceRestart(ctx)
	default:
		_, _ = fmt.Fprintf(ctx.Stderr, "unknown service subcommand: %s\n", ctx.Args[0])
		return fmt.Errorf("unknown service subcommand: %s", ctx.Args[0])
	}
}

func runServiceHelp(ctx Context) error {
	_, err := fmt.Fprint(ctx.Stdout, serviceHelp())
	return err
}

func serviceHelp() string {
	return `DevBox Service commands

Usage:
  devbox service <subcommand>

Available subcommands:
  help                    Show Service command help
  list                    List available Services
  info <name>             Show catalog details for one Service
  render <name>           Render one Service as Docker Compose YAML
  up <name> [options]     Start one Service locally
  down <name>             Stop one local Service workspace
  logs <name>             Follow logs for one local Service workspace
  status <name>           Show local runtime status for one Service
  restart <name>          Restart one local Service workspace

Examples:
  devbox service list
  devbox service info postgres
  devbox service render postgres
  devbox service up postgres
  devbox service up postgres --version 16
  devbox service up postgres --image postgres:16 --target-port 5432 --published-port 55432
  devbox service up postgres --env POSTGRES_DB:demo --volume $PWD/data:/var/lib/postgresql/data
  devbox service status postgres
  devbox service restart postgres
  devbox service logs postgres
  devbox service down postgres
`
}

func runServiceList(ctx Context) error {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return err
	}
	rows := make([][2]string, 0, len(catalog.Services))
	for _, service := range catalog.ListServices() {
		rows = append(rows, [2]string{service.Metadata.Name, service.Metadata.Description})
	}
	renderNameDescriptionTable(ctx.Stdout, "Services", rows)
	return nil
}

func runStackList(ctx Context) error {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return err
	}

	rows := make([][2]string, 0, len(catalog.Stacks))
	for _, stack := range catalog.ListStacks() {
		rows = append(rows, [2]string{stack.Metadata.Name, stack.Metadata.Description})
	}
	renderNameDescriptionTable(ctx.Stdout, "Stacks", rows)
	return nil
}

func runArchitectureList(ctx Context) error {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return err
	}

	_, _ = fmt.Fprintln(ctx.Stdout, "NAME               DESCRIPTION")
	for _, architecture := range catalog.ListArchitectures() {
		_, _ = fmt.Fprintf(ctx.Stdout, "%-18s %s\n", architecture.Metadata.Name, architecture.Metadata.Description)
	}
	return nil
}

func runServiceInfo(ctx Context) error {
	if len(ctx.Args) < 2 {
		_, _ = fmt.Fprint(ctx.Stderr, "service info requires a service name\n")
		return fmt.Errorf("service info requires a service name")
	}

	catalog, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return err
	}

	name := ctx.Args[1]
	service, ok := catalog.FindService(name)
	if !ok {
		_, _ = fmt.Fprintf(ctx.Stderr, "service not found: %s\n", name)
		return fmt.Errorf("service not found: %s", name)
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Name: %s\n", service.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Description: %s\n", service.Metadata.Description)
	_, _ = fmt.Fprintf(ctx.Stdout, "Image: %s\n", service.Spec.Image)

	_, _ = fmt.Fprintln(ctx.Stdout, "Ports:")
	if len(service.Spec.Ports) == 0 {
		_, _ = fmt.Fprintln(ctx.Stdout, "  none")
	} else {
		for _, port := range service.Spec.Ports {
			_, _ = fmt.Fprintf(ctx.Stdout, "  %d:%d\n", port.Published, port.Target)
		}
	}

	_, _ = fmt.Fprintln(ctx.Stdout, "Environment:")
	if len(service.Spec.Env) == 0 {
		_, _ = fmt.Fprintln(ctx.Stdout, "  none")
	} else {
		keys := make([]string, 0, len(service.Spec.Env))
		for key := range service.Spec.Env {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			_, _ = fmt.Fprintf(ctx.Stdout, "  %s\n", key)
		}
	}

	_, _ = fmt.Fprintln(ctx.Stdout, "Volumes:")
	if len(service.Spec.Volumes) == 0 {
		_, _ = fmt.Fprintln(ctx.Stdout, "  none")
	} else {
		for _, volume := range service.Spec.Volumes {
			_, _ = fmt.Fprintf(ctx.Stdout, "  %s:%s\n", volume.Name, volume.Target)
		}
	}

	return nil
}

func runStackInfo(ctx Context) error {
	stack, services, err := loadStackArg(ctx, "info")
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Name: %s\n", stack.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Description: %s\n", stack.Metadata.Description)
	_, _ = fmt.Fprintln(ctx.Stdout, "Services:")
	for _, service := range services {
		_, _ = fmt.Fprintf(ctx.Stdout, "  %s\n", service.Metadata.Name)
	}
	return nil
}

func runServiceRender(ctx Context) error {
	service, _, err := loadServiceArg(ctx, "render")
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(ctx.Stdout, compose.RenderService(service))
	return err
}

func runStackRender(ctx Context) error {
	_, services, err := loadStackArg(ctx, "render")
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(ctx.Stdout, compose.RenderStack(services))
	return err
}

func runArchitectureInfo(ctx Context) error {
	opts, err := parseArchitectureArgs("info", ctx.Args)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	architecture, stacks, _, err := loadArchitectureArg(ctx, "info", opts)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Name: %s\n", architecture.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Description: %s\n", architecture.Metadata.Description)
	_, _ = fmt.Fprintln(ctx.Stdout, "Stacks:")
	for _, stack := range stacks {
		_, _ = fmt.Fprintf(ctx.Stdout, "  %s\n", stack.Metadata.Name)
	}
	_, _ = fmt.Fprintln(ctx.Stdout, "Profiles:")
	if len(architecture.Spec.Profiles) == 0 {
		_, _ = fmt.Fprintln(ctx.Stdout, "  none")
		return nil
	}
	profiles := make([]string, 0, len(architecture.Spec.Profiles))
	for profile := range architecture.Spec.Profiles {
		profiles = append(profiles, profile)
	}
	sort.Strings(profiles)
	for _, profile := range profiles {
		_, _ = fmt.Fprintf(ctx.Stdout, "  %s\n", profile)
	}
	return nil
}

func runArchitectureRender(ctx Context) error {
	opts, err := parseArchitectureArgs("render", ctx.Args)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	_, _, services, err := loadArchitectureArg(ctx, "render", opts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(ctx.Stdout, compose.RenderArchitecture(services))
	return err
}

func (a *App) runDoctor(ctx Context) error {
	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	if err := a.serviceRunner.Doctor(context.Background()); err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "DevBox doctor failed: %v\n", err)
		return err
	}
	_, _ = fmt.Fprintln(ctx.Stdout, "DevBox doctor passed")
	_, _ = fmt.Fprintln(ctx.Stdout, "Docker and Docker Compose are available")
	return nil
}

func (a *App) runServiceUp(ctx Context) error {
	opts, err := parseServiceUpArgs(ctx.Args)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	if opts.name == "" {
		_, _ = fmt.Fprint(ctx.Stderr, "service up requires a service name\n")
		return fmt.Errorf("service up requires a service name")
	}

	catalogRef, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return err
	}

	service, ok := catalogRef.FindService(opts.name)
	if !ok {
		_, _ = fmt.Fprintf(ctx.Stderr, "service not found: %s\n", opts.name)
		return fmt.Errorf("service not found: %s", opts.name)
	}

	overrides, err := opts.overrides()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	if !overrides.IsZero() {
		service, err = catalogRef.ApplyServiceOverrides(service.Metadata.Name, overrides)
		if err != nil {
			_, _ = fmt.Fprintf(ctx.Stderr, "failed to override service %s: %v\n", opts.name, err)
			return err
		}
	}
	if opts.version != "" {
		service.Spec.Image = imageWithVersion(service.Spec.Image, opts.version)
	}

	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.Up(context.Background(), service)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to start service %s: %v\n", opts.name, err)
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Service %s started\n", service.Metadata.Name)
	if opts.version != "" {
		_, _ = fmt.Fprintf(ctx.Stdout, "Version: %s\n", opts.version)
	}
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runStackUp(ctx Context) error {
	stack, services, err := loadStackArg(ctx, "up")
	if err != nil {
		return err
	}
	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.UpStack(context.Background(), stack, services)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to start stack %s: %v\n", stack.Metadata.Name, err)
		return err
	}
	_, _ = fmt.Fprintf(ctx.Stdout, "Stack %s started\n", stack.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runStackDown(ctx Context) error {
	stack, _, err := loadStackArg(ctx, "down")
	if err != nil {
		return err
	}
	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.DownStack(context.Background(), stack)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to stop stack %s: %v\n", stack.Metadata.Name, err)
		return err
	}
	_, _ = fmt.Fprintf(ctx.Stdout, "Stack %s stopped\n", stack.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runArchitectureUp(ctx Context) error {
	opts, err := parseArchitectureArgs("up", ctx.Args)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	architecture, stacks, services, err := loadArchitectureArg(ctx, "up", opts)
	if err != nil {
		return err
	}
	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.UpArchitecture(context.Background(), architecture, opts.profile, stacks, services)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to start architecture %s: %v\n", architecture.Metadata.Name, err)
		return err
	}
	_, _ = fmt.Fprintf(ctx.Stdout, "Architecture %s started\n", architecture.Metadata.Name)
	if opts.profile != "" {
		_, _ = fmt.Fprintf(ctx.Stdout, "Profile: %s\n", opts.profile)
	}
	_, _ = fmt.Fprintf(ctx.Stdout, "Target: %s\n", opts.target)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runArchitectureDown(ctx Context) error {
	opts, err := parseArchitectureArgs("down", ctx.Args)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}

	architecture, _, _, err := loadArchitectureArg(ctx, "down", opts)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", err)
		return err
	}
	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}

	result, err := a.serviceRunner.DownArchitecture(context.Background(), architecture)
	if err != nil {
		wrapped := fmt.Errorf("failed to stop architecture %s: %w", architecture.Metadata.Name, err)
		_, _ = fmt.Fprintf(ctx.Stderr, "%v\n", wrapped)
		return wrapped
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Architecture %s stopped\n", architecture.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runServiceStatus(ctx Context) error {
	service, name, err := loadServiceArg(ctx, "status")
	if err != nil {
		return err
	}

	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.Status(context.Background(), service)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to read service status %s: %v\n", name, err)
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Service %s status checked\n", service.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runServiceRestart(ctx Context) error {
	service, name, err := loadServiceArg(ctx, "restart")
	if err != nil {
		return err
	}

	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.Restart(context.Background(), service)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to restart service %s: %v\n", name, err)
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Service %s restarted\n", service.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func (a *App) runServiceLogs(ctx Context) error {
	service, name, err := loadServiceArg(ctx, "logs")
	if err != nil {
		return err
	}

	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	if _, err := a.serviceRunner.Logs(context.Background(), service); err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to read service logs %s: %v\n", name, err)
		return err
	}

	return nil
}

func (a *App) runServiceDown(ctx Context) error {
	service, name, err := loadServiceArg(ctx, "down")
	if err != nil {
		return err
	}

	if a.serviceRunner == nil {
		return fmt.Errorf("service runtime is not configured")
	}
	result, err := a.serviceRunner.Down(context.Background(), service)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to stop service %s: %v\n", name, err)
		return err
	}

	_, _ = fmt.Fprintf(ctx.Stdout, "Service %s stopped\n", service.Metadata.Name)
	_, _ = fmt.Fprintf(ctx.Stdout, "Workspace: %s\n", result.Workspace)
	_, _ = fmt.Fprintf(ctx.Stdout, "Compose file: %s\n", result.ComposeFile)
	return nil
}

func loadServiceArg(ctx Context, subcommand string) (catalog.Service, string, error) {
	if len(ctx.Args) < 2 {
		_, _ = fmt.Fprintf(ctx.Stderr, "service %s requires a service name\n", subcommand)
		return catalog.Service{}, "", fmt.Errorf("service %s requires a service name", subcommand)
	}

	cat, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return catalog.Service{}, "", err
	}

	name := ctx.Args[1]
	service, ok := cat.FindService(name)
	if !ok {
		_, _ = fmt.Fprintf(ctx.Stderr, "service not found: %s\n", name)
		return catalog.Service{}, "", fmt.Errorf("service not found: %s", name)
	}

	return service, name, nil
}

func loadStackArg(ctx Context, subcommand string) (catalog.Stack, []catalog.Service, error) {
	if len(ctx.Args) < 2 {
		_, _ = fmt.Fprintf(ctx.Stderr, "stack %s requires a stack name\n", subcommand)
		return catalog.Stack{}, nil, fmt.Errorf("stack %s requires a stack name", subcommand)
	}

	cat, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return catalog.Stack{}, nil, err
	}

	name := ctx.Args[1]
	stack, ok := cat.FindStack(name)
	if !ok {
		_, _ = fmt.Fprintf(ctx.Stderr, "stack not found: %s\n", name)
		return catalog.Stack{}, nil, fmt.Errorf("stack not found: %s", name)
	}
	services, err := cat.ResolveStackServices(stack)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to resolve stack %s: %v\n", name, err)
		return catalog.Stack{}, nil, err
	}
	return stack, services, nil
}

type architectureOptions struct {
	name    string
	profile string
	target  string
}

func parseArchitectureArgs(subcommand string, args []string) (architectureOptions, error) {
	if len(args) < 2 {
		return architectureOptions{}, nil
	}

	opts := architectureOptions{
		name:   strings.TrimSpace(args[1]),
		target: "local",
	}
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "--profile":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return architectureOptions{}, fmt.Errorf("architecture %s --profile requires a profile", subcommand)
			}
			opts.profile = strings.TrimSpace(args[i+1])
			i++
		case "--target":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return architectureOptions{}, fmt.Errorf("architecture %s --target requires a target", subcommand)
			}
			opts.target = strings.TrimSpace(args[i+1])
			i++
		default:
			return architectureOptions{}, fmt.Errorf("unknown architecture %s option: %s", subcommand, args[i])
		}
	}
	if opts.target != "local" {
		return architectureOptions{}, fmt.Errorf("unsupported architecture target: %s", opts.target)
	}
	return opts, nil
}

func loadArchitectureArg(ctx Context, subcommand string, opts architectureOptions) (catalog.Architecture, []catalog.Stack, []catalog.Service, error) {
	if opts.name == "" {
		_, _ = fmt.Fprintf(ctx.Stderr, "architecture %s requires an architecture name\n", subcommand)
		return catalog.Architecture{}, nil, nil, fmt.Errorf("architecture %s requires an architecture name", subcommand)
	}

	cat, err := catalog.LoadDefault()
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to load catalog: %v\n", err)
		return catalog.Architecture{}, nil, nil, err
	}

	architecture, ok := cat.FindArchitecture(opts.name)
	if !ok {
		_, _ = fmt.Fprintf(ctx.Stderr, "architecture not found: %s\n", opts.name)
		return catalog.Architecture{}, nil, nil, fmt.Errorf("architecture not found: %s", opts.name)
	}
	stacks, err := cat.ResolveArchitectureStacks(architecture, opts.profile)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to resolve architecture %s: %v\n", opts.name, err)
		return catalog.Architecture{}, nil, nil, err
	}
	services, err := cat.ResolveArchitectureServices(architecture, opts.profile)
	if err != nil {
		_, _ = fmt.Fprintf(ctx.Stderr, "failed to resolve architecture %s: %v\n", opts.name, err)
		return catalog.Architecture{}, nil, nil, err
	}
	return architecture, stacks, services, nil
}

type serviceUpOptions struct {
	name           string
	version        string
	image          string
	targetPorts    []int
	publishedPorts []int
	volumes        []catalog.Volume
	env            []catalog.EnvVar
}

func parseServiceUpArgs(args []string) (serviceUpOptions, error) {
	if len(args) < 2 {
		return serviceUpOptions{}, nil
	}

	opts := serviceUpOptions{name: strings.TrimSpace(args[1])}
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "--version":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return serviceUpOptions{}, fmt.Errorf("service up --version requires a version")
			}
			opts.version = strings.TrimSpace(args[i+1])
			i++
		case "--image":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return serviceUpOptions{}, fmt.Errorf("service up --image requires an image")
			}
			opts.image = strings.TrimSpace(args[i+1])
			i++
		case "--target-port":
			value, err := parseCLIIntFlag("service up --target-port", args, i)
			if err != nil {
				return serviceUpOptions{}, err
			}
			opts.targetPorts = append(opts.targetPorts, value)
			i++
		case "--published-port":
			value, err := parseCLIIntFlag("service up --published-port", args, i)
			if err != nil {
				return serviceUpOptions{}, err
			}
			opts.publishedPorts = append(opts.publishedPorts, value)
			i++
		case "--volume":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return serviceUpOptions{}, fmt.Errorf("service up --volume requires a source:target mapping")
			}
			volume, err := parseVolumeOverride(args[i+1])
			if err != nil {
				return serviceUpOptions{}, fmt.Errorf("service up --volume %v", err)
			}
			opts.volumes = append(opts.volumes, volume)
			i++
		case "--env":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "-") {
				return serviceUpOptions{}, fmt.Errorf("service up --env requires a name:value mapping")
			}
			env, err := parseEnvOverride(args[i+1])
			if err != nil {
				return serviceUpOptions{}, fmt.Errorf("service up --env %v", err)
			}
			opts.env = append(opts.env, env)
			i++
		default:
			return serviceUpOptions{}, fmt.Errorf("unknown service up option: %s", args[i])
		}
	}

	return opts, nil
}

func (o serviceUpOptions) overrides() (catalog.ServiceOverrides, error) {
	overrides := catalog.ServiceOverrides{
		Image:   o.image,
		Volumes: append([]catalog.Volume(nil), o.volumes...),
		Env:     append([]catalog.EnvVar(nil), o.env...),
	}
	if len(o.targetPorts) != len(o.publishedPorts) {
		return catalog.ServiceOverrides{}, fmt.Errorf("service up requires matching --target-port and --published-port pairs")
	}
	for i := range o.targetPorts {
		overrides.Ports = append(overrides.Ports, catalog.Port{
			Target:    o.targetPorts[i],
			Published: o.publishedPorts[i],
		})
	}
	return overrides, nil
}

func parseCLIIntFlag(flag string, args []string, index int) (int, error) {
	if index+1 >= len(args) || strings.TrimSpace(args[index+1]) == "" || strings.HasPrefix(args[index+1], "-") {
		return 0, fmt.Errorf("%s requires a number", flag)
	}
	value, err := strconv.Atoi(strings.TrimSpace(args[index+1]))
	if err != nil {
		return 0, fmt.Errorf("%s requires a number", flag)
	}
	return value, nil
}

func parseVolumeOverride(value string) (catalog.Volume, error) {
	parts := strings.SplitN(strings.TrimSpace(value), ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return catalog.Volume{}, fmt.Errorf("requires a source:target mapping")
	}
	source := strings.TrimSpace(parts[0])
	target := strings.TrimSpace(parts[1])
	if looksLikeBindMount(source) {
		return catalog.Volume{LocalPath: source, ContainerPath: target}, nil
	}
	return catalog.Volume{Name: source, Target: target}, nil
}

func parseEnvOverride(value string) (catalog.EnvVar, error) {
	parts := strings.SplitN(strings.TrimSpace(value), ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
		return catalog.EnvVar{}, fmt.Errorf("requires a name:value mapping")
	}
	return catalog.EnvVar{Name: strings.TrimSpace(parts[0]), Value: strings.TrimSpace(parts[1])}, nil
}

func looksLikeBindMount(source string) bool {
	return strings.HasPrefix(source, "/") ||
		strings.HasPrefix(source, ".") ||
		strings.HasPrefix(source, "~") ||
		strings.HasPrefix(source, "$")
}

func imageWithVersion(image string, version string) string {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[:lastColon+1] + version
	}
	return image + ":" + version
}

func renderNameDescriptionTable(w io.Writer, title string, rows [][2]string) {
	nameWidth := len("NAME")
	for _, row := range rows {
		if len(row[0]) > nameWidth {
			nameWidth = len(row[0])
		}
	}
	_, _ = fmt.Fprintf(w, "%s (%d)\n", title, len(rows))
	_, _ = fmt.Fprintf(w, "%-*s  %s\n", nameWidth, "NAME", "DESCRIPTION")
	_, _ = fmt.Fprintf(w, "%s  %s\n", strings.Repeat("-", nameWidth), strings.Repeat("-", len("DESCRIPTION")))
	for _, row := range rows {
		_, _ = fmt.Fprintf(w, "%-*s  %s\n", nameWidth, row[0], row[1])
	}
}
