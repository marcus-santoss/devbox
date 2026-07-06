package runtime

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"devbox/internal/catalog"
)

func TestExecutorUpWritesComposeMetadataAndRunsDockerCompose(t *testing.T) {
	service := testService()
	compose := &fakeComposeRunner{}

	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
		PortChecker:   PortCheckerFunc(func(published int) error { return nil }),
	}

	result, err := executor.Up(context.Background(), service)
	if err != nil {
		t.Fatalf("Up returned error: %v", err)
	}

	wantWorkspace := filepath.Join(executor.WorkspaceRoot, "services", "postgres")
	wantComposeFile := filepath.Join(wantWorkspace, "docker-compose.yml")
	wantMetadataFile := filepath.Join(wantWorkspace, "metadata.json")
	if result.Workspace != wantWorkspace {
		t.Fatalf("workspace mismatch: want %q, got %q", wantWorkspace, result.Workspace)
	}
	if result.ComposeFile != wantComposeFile {
		t.Fatalf("compose file mismatch: want %q, got %q", wantComposeFile, result.ComposeFile)
	}
	if result.MetadataFile != wantMetadataFile {
		t.Fatalf("metadata file mismatch: want %q, got %q", wantMetadataFile, result.MetadataFile)
	}
	if !reflect.DeepEqual(compose.calls, []string{"check-available", "check-daemon", "up"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}

	contents, err := os.ReadFile(wantComposeFile)
	if err != nil {
		t.Fatalf("failed to read compose file: %v", err)
	}
	if !strings.Contains(string(contents), "image: postgres:17") {
		t.Fatalf("expected compose file to contain image, got %q", string(contents))
	}

	metadata, err := os.ReadFile(wantMetadataFile)
	if err != nil {
		t.Fatalf("failed to read metadata file: %v", err)
	}
	for _, text := range []string{`"serviceName": "postgres"`, `"image": "postgres:17"`, `"target": "local"`} {
		if !strings.Contains(string(metadata), text) {
			t.Fatalf("expected metadata to contain %q, got %q", text, string(metadata))
		}
	}
}

func TestExecutorUpReturnsConfigurationError(t *testing.T) {
	executor := &Executor{WorkspaceRoot: t.TempDir()}

	_, err := executor.Up(context.Background(), testService())
	if err == nil {
		t.Fatal("expected error for missing runtime configuration")
	}
	if !strings.Contains(err.Error(), "service runtime is not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorUpReturnsWorkspaceError(t *testing.T) {
	rootFile := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(rootFile, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("failed to create root file: %v", err)
	}

	executor := &Executor{
		WorkspaceRoot: rootFile,
		Compose:       &fakeComposeRunner{},
	}

	if _, err := executor.Up(context.Background(), testService()); err == nil {
		t.Fatal("expected workspace error")
	}
}

func TestExecutorUpReturnsComposeError(t *testing.T) {
	wantErr := errors.New("docker unavailable")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "up", err: wantErr},
	}

	if _, err := executor.Up(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected compose error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpReturnsPortError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
		PortChecker: PortCheckerFunc(func(published int) error {
			return errors.New("address already in use")
		}),
	}

	_, err := executor.Up(context.Background(), testServiceWithPort())
	if err == nil {
		t.Fatal("expected port error")
	}
	if !strings.Contains(err.Error(), "port 5432 is not available") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorDownRunsDockerCompose(t *testing.T) {
	service := testService()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	result, err := executor.Down(context.Background(), service)
	if err != nil {
		t.Fatalf("Down returned error: %v", err)
	}

	if result.Workspace != workspace {
		t.Fatalf("workspace mismatch: want %q, got %q", workspace, result.Workspace)
	}
	if !reflect.DeepEqual(compose.calls, []string{"down"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
}

func TestExecutorDownReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
	}

	_, err := executor.Down(context.Background(), testService())
	if err == nil {
		t.Fatal("expected missing compose file error")
	}
	if !strings.Contains(err.Error(), "run up first") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorUpStackWritesComposeMetadataAndRunsDockerCompose(t *testing.T) {
	stack := testStack()
	services := []catalog.Service{testServiceWithPort(), testKeycloakService()}
	compose := &fakeComposeRunner{}
	checkedPorts := []int{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
		PortChecker: PortCheckerFunc(func(published int) error {
			checkedPorts = append(checkedPorts, published)
			return nil
		}),
	}

	result, err := executor.UpStack(context.Background(), stack, services)
	if err != nil {
		t.Fatalf("UpStack returned error: %v", err)
	}

	wantWorkspace := filepath.Join(executor.WorkspaceRoot, "stacks", "keycloak-local")
	wantComposeFile := filepath.Join(wantWorkspace, "docker-compose.yml")
	wantMetadataFile := filepath.Join(wantWorkspace, "metadata.json")
	if result.Workspace != wantWorkspace {
		t.Fatalf("workspace mismatch: want %q, got %q", wantWorkspace, result.Workspace)
	}
	if result.ComposeFile != wantComposeFile {
		t.Fatalf("compose file mismatch: want %q, got %q", wantComposeFile, result.ComposeFile)
	}
	if result.MetadataFile != wantMetadataFile {
		t.Fatalf("metadata file mismatch: want %q, got %q", wantMetadataFile, result.MetadataFile)
	}
	if !reflect.DeepEqual(compose.calls, []string{"check-available", "check-daemon", "up"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
	if !reflect.DeepEqual(checkedPorts, []int{5432, 8080}) {
		t.Fatalf("checked ports mismatch: got %#v", checkedPorts)
	}

	contents, err := os.ReadFile(wantComposeFile)
	if err != nil {
		t.Fatalf("failed to read compose file: %v", err)
	}
	for _, text := range []string{"  postgres:", "  keycloak:", "keycloak_data: {}"} {
		if !strings.Contains(string(contents), text) {
			t.Fatalf("expected compose file to contain %q, got %q", text, string(contents))
		}
	}

	metadata, err := os.ReadFile(wantMetadataFile)
	if err != nil {
		t.Fatalf("failed to read metadata file: %v", err)
	}
	for _, text := range []string{`"stackName": "keycloak-local"`, `"postgres"`, `"keycloak"`, `"target": "local"`} {
		if !strings.Contains(string(metadata), text) {
			t.Fatalf("expected metadata to contain %q, got %q", text, string(metadata))
		}
	}
}

func TestExecutorUpStackReturnsPortError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
		PortChecker: PortCheckerFunc(func(published int) error {
			return errors.New("address already in use")
		}),
	}

	_, err := executor.UpStack(context.Background(), testStack(), []catalog.Service{testKeycloakService()})
	if err == nil {
		t.Fatal("expected port error")
	}
	if !strings.Contains(err.Error(), "port 8080 is not available") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorUpStackReturnsAvailabilityError(t *testing.T) {
	wantErr := errors.New("docker missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-available", err: wantErr},
	}

	if _, err := executor.UpStack(context.Background(), testStack(), []catalog.Service{testService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected availability error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpStackReturnsDaemonError(t *testing.T) {
	wantErr := errors.New("daemon missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-daemon", err: wantErr},
	}

	if _, err := executor.UpStack(context.Background(), testStack(), []catalog.Service{testService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected daemon error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpStackReturnsWorkspaceError(t *testing.T) {
	rootFile := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(rootFile, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("failed to create root file: %v", err)
	}
	executor := &Executor{
		WorkspaceRoot: rootFile,
		Compose:       &fakeComposeRunner{},
	}

	if _, err := executor.UpStack(context.Background(), testStack(), []catalog.Service{testService()}); err == nil {
		t.Fatal("expected workspace error")
	}
}

func TestExecutorUpStackReturnsComposeError(t *testing.T) {
	wantErr := errors.New("compose failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "up", err: wantErr},
	}

	if _, err := executor.UpStack(context.Background(), testStack(), []catalog.Service{testService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected compose error %v, got %v", wantErr, err)
	}
}

func TestExecutorDownStackRunsDockerCompose(t *testing.T) {
	stack := testStack()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, _ := executor.stackPaths(stack)
	writeComposeFixture(t, workspace, composeFile)

	result, err := executor.DownStack(context.Background(), stack)
	if err != nil {
		t.Fatalf("DownStack returned error: %v", err)
	}

	if result.Workspace != workspace {
		t.Fatalf("workspace mismatch: want %q, got %q", workspace, result.Workspace)
	}
	if !reflect.DeepEqual(compose.calls, []string{"down"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
}

func TestExecutorDownStackReturnsComposeError(t *testing.T) {
	stack := testStack()
	wantErr := errors.New("down failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "down", err: wantErr},
	}
	workspace, composeFile, _ := executor.stackPaths(stack)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.DownStack(context.Background(), stack); !errors.Is(err, wantErr) {
		t.Fatalf("expected down error %v, got %v", wantErr, err)
	}
}

func TestExecutorDownStackReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
	}

	_, err := executor.DownStack(context.Background(), testStack())
	if err == nil {
		t.Fatal("expected missing compose file error")
	}
	if !strings.Contains(err.Error(), "run up first") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorUpArchitectureWritesArtifactsAndRunsDockerCompose(t *testing.T) {
	architecture := testArchitecture()
	stacks := []catalog.Stack{testLakehouseStack()}
	services := []catalog.Service{testMinioService(), testTrinoService(), testPySparkService()}
	compose := &fakeComposeRunner{}
	checkedPorts := []int{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
		PortChecker: PortCheckerFunc(func(published int) error {
			checkedPorts = append(checkedPorts, published)
			return nil
		}),
	}

	result, err := executor.UpArchitecture(context.Background(), architecture, "minimal", stacks, services)
	if err != nil {
		t.Fatalf("UpArchitecture returned error: %v", err)
	}

	workspace, composeFile, metadataFile, readmeFile, diagramFile := executor.architecturePaths(architecture)
	if result.Workspace != workspace || result.ComposeFile != composeFile || result.MetadataFile != metadataFile {
		t.Fatalf("unexpected result: %#v", result)
	}
	if !reflect.DeepEqual(compose.calls, []string{"check-available", "check-daemon", "up"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
	if !reflect.DeepEqual(checkedPorts, []int{9000, 9001, 8080, 8888}) {
		t.Fatalf("checked ports mismatch: got %#v", checkedPorts)
	}

	for _, path := range []string{composeFile, metadataFile, readmeFile, diagramFile} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected artifact %s: %v", path, err)
		}
	}

	readme, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatalf("failed to read README: %v", err)
	}
	for _, text := range []string{"Architecture: lakehouse-minimal", "Profile: minimal", "- lakehouse-minimal"} {
		if !strings.Contains(string(readme), text) {
			t.Fatalf("expected README to contain %q, got %q", text, string(readme))
		}
	}

	diagram, err := os.ReadFile(diagramFile)
	if err != nil {
		t.Fatalf("failed to read diagram: %v", err)
	}
	for _, text := range []string{"graph TD", "Architecture: lakehouse-minimal", "Stack: lakehouse-minimal", "Service: minio"} {
		if !strings.Contains(string(diagram), text) {
			t.Fatalf("expected diagram to contain %q, got %q", text, string(diagram))
		}
	}
}

func TestExecutorUpArchitectureReturnsPortError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
		PortChecker: PortCheckerFunc(func(published int) error {
			return errors.New("address already in use")
		}),
	}

	_, err := executor.UpArchitecture(context.Background(), testArchitecture(), "", []catalog.Stack{testLakehouseStack()}, []catalog.Service{testMinioService()})
	if err == nil {
		t.Fatal("expected port error")
	}
	if !strings.Contains(err.Error(), "port 9000 is not available") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorUpArchitectureReturnsAvailabilityError(t *testing.T) {
	wantErr := errors.New("docker missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-available", err: wantErr},
	}

	if _, err := executor.UpArchitecture(context.Background(), testArchitecture(), "", []catalog.Stack{testLakehouseStack()}, []catalog.Service{testMinioService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected availability error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpArchitectureReturnsDaemonError(t *testing.T) {
	wantErr := errors.New("daemon missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-daemon", err: wantErr},
	}

	if _, err := executor.UpArchitecture(context.Background(), testArchitecture(), "", []catalog.Stack{testLakehouseStack()}, []catalog.Service{testMinioService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected daemon error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpArchitectureReturnsWorkspaceError(t *testing.T) {
	rootFile := filepath.Join(t.TempDir(), "root-file")
	if err := os.WriteFile(rootFile, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("failed to create root file: %v", err)
	}
	executor := &Executor{
		WorkspaceRoot: rootFile,
		Compose:       &fakeComposeRunner{},
	}

	if _, err := executor.UpArchitecture(context.Background(), testArchitecture(), "", []catalog.Stack{testLakehouseStack()}, []catalog.Service{testMinioService()}); err == nil {
		t.Fatal("expected workspace error")
	}
}

func TestExecutorUpArchitectureReturnsComposeError(t *testing.T) {
	wantErr := errors.New("compose failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "up", err: wantErr},
	}

	if _, err := executor.UpArchitecture(context.Background(), testArchitecture(), "", []catalog.Stack{testLakehouseStack()}, []catalog.Service{testMinioService()}); !errors.Is(err, wantErr) {
		t.Fatalf("expected compose error %v, got %v", wantErr, err)
	}
}

func TestExecutorDownArchitectureRunsDockerCompose(t *testing.T) {
	architecture := testArchitecture()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, metadataFile, _, _ := executor.architecturePaths(architecture)
	writeComposeFixture(t, workspace, composeFile)

	result, err := executor.DownArchitecture(context.Background(), architecture)
	if err != nil {
		t.Fatalf("DownArchitecture returned error: %v", err)
	}

	if result.Workspace != workspace || result.ComposeFile != composeFile || result.MetadataFile != metadataFile {
		t.Fatalf("unexpected result: %#v", result)
	}
	if !reflect.DeepEqual(compose.calls, []string{"down"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
}

func TestExecutorDownArchitectureReturnsComposeError(t *testing.T) {
	architecture := testArchitecture()
	wantErr := errors.New("down failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "down", err: wantErr},
	}
	workspace, composeFile, _, _, _ := executor.architecturePaths(architecture)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.DownArchitecture(context.Background(), architecture); !errors.Is(err, wantErr) {
		t.Fatalf("expected down error %v, got %v", wantErr, err)
	}
}

func TestExecutorDownArchitectureReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
	}

	_, err := executor.DownArchitecture(context.Background(), testArchitecture())
	if err == nil {
		t.Fatal("expected missing compose file error")
	}
	if !strings.Contains(err.Error(), "run up first") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecutorLogsRunsDockerCompose(t *testing.T) {
	service := testService()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Logs(context.Background(), service); err != nil {
		t.Fatalf("Logs returned error: %v", err)
	}

	if !reflect.DeepEqual(compose.calls, []string{"logs"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
}

func TestExecutorLogsReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
	}

	if _, err := executor.Logs(context.Background(), testService()); err == nil {
		t.Fatal("expected missing compose file error")
	}
}

func TestExecutorLogsReturnsComposeError(t *testing.T) {
	service := testService()
	wantErr := errors.New("logs failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "logs", err: wantErr},
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Logs(context.Background(), service); !errors.Is(err, wantErr) {
		t.Fatalf("expected logs error %v, got %v", wantErr, err)
	}
}

func TestExecutorStatusRunsDockerCompose(t *testing.T) {
	service := testService()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Status(context.Background(), service); err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	if !reflect.DeepEqual(compose.calls, []string{"status"}) {
		t.Fatalf("compose calls mismatch: got %#v", compose.calls)
	}
}

func TestExecutorStatusReturnsMissingComposeError(t *testing.T) {
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{},
	}

	if _, err := executor.Status(context.Background(), testService()); err == nil {
		t.Fatal("expected missing compose file error")
	}
}

func TestExecutorStatusReturnsComposeError(t *testing.T) {
	service := testService()
	wantErr := errors.New("status failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "status", err: wantErr},
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Status(context.Background(), service); !errors.Is(err, wantErr) {
		t.Fatalf("expected status error %v, got %v", wantErr, err)
	}
}

func TestExecutorRestartRunsDownThenUp(t *testing.T) {
	service := testService()
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Restart(context.Background(), service); err != nil {
		t.Fatalf("Restart returned error: %v", err)
	}

	want := []string{"down", "check-available", "check-daemon", "up"}
	if !reflect.DeepEqual(compose.calls, want) {
		t.Fatalf("compose calls mismatch: want %#v, got %#v", want, compose.calls)
	}
}

func TestExecutorRestartReturnsDownError(t *testing.T) {
	service := testService()
	wantErr := errors.New("down failed")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "down", err: wantErr},
	}
	workspace, composeFile, _ := executor.servicePaths(service)
	writeComposeFixture(t, workspace, composeFile)

	if _, err := executor.Restart(context.Background(), service); !errors.Is(err, wantErr) {
		t.Fatalf("expected down error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpReturnsAvailabilityError(t *testing.T) {
	wantErr := errors.New("docker missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-available", err: wantErr},
	}

	if _, err := executor.Up(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected availability error %v, got %v", wantErr, err)
	}
}

func TestExecutorUpReturnsDaemonError(t *testing.T) {
	wantErr := errors.New("daemon missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-daemon", err: wantErr},
	}

	if _, err := executor.Up(context.Background(), testService()); !errors.Is(err, wantErr) {
		t.Fatalf("expected daemon error %v, got %v", wantErr, err)
	}
}

func TestExecutorDoctorChecksRuntime(t *testing.T) {
	compose := &fakeComposeRunner{}
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       compose,
	}

	if err := executor.Doctor(context.Background()); err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}

	want := []string{"check-available", "check-daemon"}
	if !reflect.DeepEqual(compose.calls, want) {
		t.Fatalf("compose calls mismatch: want %#v, got %#v", want, compose.calls)
	}
}

func TestExecutorDoctorReturnsAvailabilityError(t *testing.T) {
	wantErr := errors.New("docker missing")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-available", err: wantErr},
	}

	if err := executor.Doctor(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("expected availability error %v, got %v", wantErr, err)
	}
}

func TestExecutorDoctorReturnsDaemonError(t *testing.T) {
	wantErr := errors.New("daemon unavailable")
	executor := &Executor{
		WorkspaceRoot: t.TempDir(),
		Compose:       &fakeComposeRunner{errOn: "check-daemon", err: wantErr},
	}

	if err := executor.Doctor(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("expected daemon error %v, got %v", wantErr, err)
	}
}

func TestDockerComposeWrapperRunsExpectedCommands(t *testing.T) {
	runner := &recordingRunner{}
	dockerCompose := &DockerCompose{
		Runner: runner,
		LookPath: func(file string) (string, error) {
			return "/usr/bin/" + file, nil
		},
	}

	ctx := context.Background()
	if err := dockerCompose.CheckAvailable(ctx); err != nil {
		t.Fatalf("CheckAvailable returned error: %v", err)
	}
	if err := dockerCompose.CheckDaemon(ctx); err != nil {
		t.Fatalf("CheckDaemon returned error: %v", err)
	}
	if err := dockerCompose.Up(ctx, "/tmp/work", "/tmp/work/docker-compose.yml"); err != nil {
		t.Fatalf("Up returned error: %v", err)
	}
	if err := dockerCompose.Down(ctx, "/tmp/work", "/tmp/work/docker-compose.yml"); err != nil {
		t.Fatalf("Down returned error: %v", err)
	}
	if err := dockerCompose.Logs(ctx, "/tmp/work", "/tmp/work/docker-compose.yml"); err != nil {
		t.Fatalf("Logs returned error: %v", err)
	}
	if err := dockerCompose.Status(ctx, "/tmp/work", "/tmp/work/docker-compose.yml"); err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	want := [][]string{
		{"", "docker", "compose", "version"},
		{"", "docker", "info"},
		{"/tmp/work", "docker", "compose", "-f", "/tmp/work/docker-compose.yml", "up", "-d"},
		{"/tmp/work", "docker", "compose", "-f", "/tmp/work/docker-compose.yml", "down", "-t0"},
		{"/tmp/work", "docker", "compose", "-f", "/tmp/work/docker-compose.yml", "logs", "-f"},
		{"/tmp/work", "docker", "compose", "-f", "/tmp/work/docker-compose.yml", "ps"},
	}
	if !reflect.DeepEqual(runner.calls, want) {
		t.Fatalf("runner calls mismatch:\nwant %#v\ngot  %#v", want, runner.calls)
	}
}

func TestCommandRunnerFunc(t *testing.T) {
	called := false
	runner := CommandRunnerFunc(func(ctx context.Context, dir string, name string, args ...string) error {
		called = true
		if dir != "/tmp/work" || name != "docker" {
			t.Fatalf("unexpected command: dir=%q name=%q", dir, name)
		}
		if !reflect.DeepEqual(args, []string{"version"}) {
			t.Fatalf("unexpected args: %#v", args)
		}
		return nil
	})

	if err := runner.Run(context.Background(), "/tmp/work", "docker", "version"); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !called {
		t.Fatal("expected adapted function to be called")
	}
}

func TestDockerComposeRequiresRunner(t *testing.T) {
	dockerCompose := &DockerCompose{}

	if err := dockerCompose.CheckAvailable(context.Background()); err == nil {
		t.Fatal("expected CheckAvailable runner error")
	}
	if err := dockerCompose.CheckDaemon(context.Background()); err == nil {
		t.Fatal("expected CheckDaemon runner error")
	}
}

func TestDockerComposeCheckAvailableDetectsMissingDocker(t *testing.T) {
	dockerCompose := &DockerCompose{
		Runner: &recordingRunner{},
		LookPath: func(file string) (string, error) {
			return "", errors.New("not found")
		},
	}

	err := dockerCompose.CheckAvailable(context.Background())
	if err == nil {
		t.Fatal("expected missing docker error")
	}
	if !strings.Contains(err.Error(), "docker executable not found") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDockerComposeCheckAvailableDetectsMissingComposePlugin(t *testing.T) {
	wantErr := errors.New("compose plugin missing")
	dockerCompose := &DockerCompose{
		Runner: &recordingRunner{err: wantErr},
		LookPath: func(file string) (string, error) {
			return "/usr/bin/docker", nil
		},
	}

	err := dockerCompose.CheckAvailable(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected compose plugin error %v, got %v", wantErr, err)
	}
	if !strings.Contains(err.Error(), "docker compose is not available") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDockerComposeCheckDaemonDetectsInactiveDaemon(t *testing.T) {
	dockerCompose := &DockerCompose{
		Runner: &recordingRunner{err: errors.New("cannot connect")},
	}

	err := dockerCompose.CheckDaemon(context.Background())
	if err == nil {
		t.Fatal("expected daemon error")
	}
	if !strings.Contains(err.Error(), "docker daemon is not running") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDockerComposeCommandErrors(t *testing.T) {
	wantErr := errors.New("compose failed")
	dockerCompose := &DockerCompose{Runner: &recordingRunner{err: wantErr}}
	ctx := context.Background()

	checks := []struct {
		name string
		run  func() error
		text string
	}{
		{name: "up", run: func() error { return dockerCompose.Up(ctx, "/tmp/work", "/tmp/work/docker-compose.yml") }, text: "docker compose up failed"},
		{name: "down", run: func() error { return dockerCompose.Down(ctx, "/tmp/work", "/tmp/work/docker-compose.yml") }, text: "docker compose down failed"},
		{name: "logs", run: func() error { return dockerCompose.Logs(ctx, "/tmp/work", "/tmp/work/docker-compose.yml") }, text: "docker compose logs failed"},
		{name: "status", run: func() error { return dockerCompose.Status(ctx, "/tmp/work", "/tmp/work/docker-compose.yml") }, text: "docker compose ps failed"},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			err := check.run()
			if !errors.Is(err, wantErr) {
				t.Fatalf("expected compose error %v, got %v", wantErr, err)
			}
			if !strings.Contains(err.Error(), check.text) {
				t.Fatalf("expected error to contain %q, got %v", check.text, err)
			}
		})
	}
}

func TestTCPPortChecker(t *testing.T) {
	if err := (TCPPortChecker{}).Check(0); err != nil {
		t.Fatalf("expected ephemeral port check to pass: %v", err)
	}
}

func TestTCPPortCheckerDetectsOccupiedPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen on test port: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	if err := (TCPPortChecker{}).Check(port); err == nil {
		t.Fatal("expected occupied port error")
	}
}

func TestNewDefaultExecutor(t *testing.T) {
	executor := NewDefaultExecutor()
	if executor.WorkspaceRoot == "" {
		t.Fatal("expected workspace root")
	}
	if executor.Compose == nil {
		t.Fatal("expected default compose runner")
	}
	if executor.PortChecker == nil {
		t.Fatal("expected default port checker")
	}
}

func TestOSRunnerRun(t *testing.T) {
	if err := (OSRunner{}).Run(context.Background(), t.TempDir(), "true"); err != nil {
		t.Fatalf("expected true command to succeed: %v", err)
	}
}

func writeComposeFixture(t *testing.T, workspace string, composeFile string) {
	t.Helper()
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatalf("failed to create workspace: %v", err)
	}
	if err := os.WriteFile(composeFile, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("failed to write compose file: %v", err)
	}
}

type fakeComposeRunner struct {
	calls []string
	errOn string
	err   error
}

func (f *fakeComposeRunner) CheckAvailable(ctx context.Context) error {
	f.calls = append(f.calls, "check-available")
	return f.errorFor("check-available")
}

func (f *fakeComposeRunner) CheckDaemon(ctx context.Context) error {
	f.calls = append(f.calls, "check-daemon")
	return f.errorFor("check-daemon")
}

func (f *fakeComposeRunner) Up(ctx context.Context, workspace string, composeFile string) error {
	f.calls = append(f.calls, "up")
	return f.errorFor("up")
}

func (f *fakeComposeRunner) Down(ctx context.Context, workspace string, composeFile string) error {
	f.calls = append(f.calls, "down")
	return f.errorFor("down")
}

func (f *fakeComposeRunner) Logs(ctx context.Context, workspace string, composeFile string) error {
	f.calls = append(f.calls, "logs")
	return f.errorFor("logs")
}

func (f *fakeComposeRunner) Status(ctx context.Context, workspace string, composeFile string) error {
	f.calls = append(f.calls, "status")
	return f.errorFor("status")
}

func (f *fakeComposeRunner) errorFor(call string) error {
	if f.errOn == call {
		return f.err
	}
	return nil
}

type recordingRunner struct {
	calls [][]string
	err   error
}

func (r *recordingRunner) Run(ctx context.Context, dir string, name string, args ...string) error {
	call := append([]string{dir, name}, args...)
	r.calls = append(r.calls, call)
	return r.err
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

func testServiceWithPort() catalog.Service {
	service := testService()
	service.Spec.Ports = []catalog.Port{{Published: 5432, Target: 5432}}
	return service
}

func testKeycloakService() catalog.Service {
	return catalog.Service{
		APIVersion: catalog.APIVersion,
		Kind:       "Service",
		Metadata: catalog.Metadata{
			Name:        "keycloak",
			Description: "Keycloak identity server",
		},
		Spec: catalog.ServiceSpec{
			Image:   "quay.io/keycloak/keycloak:24.0.5",
			Ports:   []catalog.Port{{Published: 8080, Target: 8080}},
			Volumes: []catalog.Volume{{Name: "keycloak_data", Target: "/opt/keycloak/data"}},
		},
	}
}

func testStack() catalog.Stack {
	return catalog.Stack{
		APIVersion: catalog.APIVersion,
		Kind:       "Stack",
		Metadata: catalog.Metadata{
			Name:        "keycloak-local",
			Description: "Local identity Stack",
		},
		Spec: catalog.StackSpec{
			Services: []string{"postgres", "keycloak"},
		},
	}
}

func testMinioService() catalog.Service {
	return catalog.Service{
		APIVersion: catalog.APIVersion,
		Kind:       "Service",
		Metadata: catalog.Metadata{
			Name:        "minio",
			Description: "S3-compatible object storage",
		},
		Spec: catalog.ServiceSpec{
			Image:   "minio/minio:latest",
			Ports:   []catalog.Port{{Published: 9000, Target: 9000}, {Published: 9001, Target: 9001}},
			Volumes: []catalog.Volume{{Name: "minio_data", Target: "/data"}},
		},
	}
}

func testTrinoService() catalog.Service {
	return catalog.Service{
		APIVersion: catalog.APIVersion,
		Kind:       "Service",
		Metadata: catalog.Metadata{
			Name:        "trino-trino-coordinator",
			Description: "Trino coordinator",
		},
		Spec: catalog.ServiceSpec{
			Image:   "trinodb/trino:latest",
			Ports:   []catalog.Port{{Published: 8080, Target: 8080}},
			Volumes: []catalog.Volume{{Name: "trino_etc", Target: "/etc/trino"}},
		},
	}
}

func testPySparkService() catalog.Service {
	return catalog.Service{
		APIVersion: catalog.APIVersion,
		Kind:       "Service",
		Metadata: catalog.Metadata{
			Name:        "pyspark",
			Description: "PySpark notebook",
		},
		Spec: catalog.ServiceSpec{
			Image: "jupyter/pyspark-notebook:java-17.0.4",
			Ports: []catalog.Port{{Published: 8888, Target: 8888}},
		},
	}
}

func testLakehouseStack() catalog.Stack {
	return catalog.Stack{
		APIVersion: catalog.APIVersion,
		Kind:       "Stack",
		Metadata: catalog.Metadata{
			Name:        "lakehouse-minimal",
			Description: "Minimal lakehouse local stack",
		},
		Spec: catalog.StackSpec{
			Services: []string{"minio", "trino-trino-coordinator", "pyspark"},
		},
	}
}

func testArchitecture() catalog.Architecture {
	return catalog.Architecture{
		APIVersion: catalog.APIVersion,
		Kind:       "Architecture",
		Metadata: catalog.Metadata{
			Name:        "lakehouse-minimal",
			Description: "Minimal local lakehouse architecture",
		},
		Spec: catalog.ArchitectureSpec{
			Stacks: []string{"lakehouse-minimal"},
			Profiles: map[string]catalog.ArchitectureProfile{
				"minimal": {Stacks: []string{"lakehouse-minimal"}},
			},
		},
	}
}
