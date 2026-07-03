package catalog

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
)

const APIVersion = "devbox/v1"

//go:embed services/*.json stacks/*.json architectures/*.json
var defaultManifestFS embed.FS

// Catalog contains the local DevBox catalog.
type Catalog struct {
	Services      []Service      `json:"services"`
	Stacks        []Stack        `json:"stacks"`
	Architectures []Architecture `json:"architectures"`
}

// Metadata describes a catalog item.
type Metadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Service is the smallest executable unit in DevBox.
type Service struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Metadata   Metadata    `json:"metadata"`
	Spec       ServiceSpec `json:"spec"`
}

// Stack is a named group of Services.
type Stack struct {
	APIVersion string    `json:"apiVersion"`
	Kind       string    `json:"kind"`
	Metadata   Metadata  `json:"metadata"`
	Spec       StackSpec `json:"spec"`
}

// StackSpec contains Stack composition defaults.
type StackSpec struct {
	Services []string `json:"services"`
}

// Architecture is a named group of Stacks.
type Architecture struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Metadata   Metadata         `json:"metadata"`
	Spec       ArchitectureSpec `json:"spec"`
}

// ArchitectureSpec contains Architecture composition defaults.
type ArchitectureSpec struct {
	Stacks   []string                       `json:"stacks,omitempty"`
	Profiles map[string]ArchitectureProfile `json:"profiles,omitempty"`
}

// ArchitectureProfile contains a named Stack selection.
type ArchitectureProfile struct {
	Stacks []string `json:"stacks"`
}

// ServiceSpec contains runtime-independent service defaults.
type ServiceSpec struct {
	Image   string            `json:"image"`
	Ports   []Port            `json:"ports,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Volumes []Volume          `json:"volumes,omitempty"`
}

// Port maps a container port to a local published port.
type Port struct {
	Target    int `json:"target"`
	Published int `json:"published"`
}

// Volume maps a named volume to a service path.
type Volume struct {
	Name   string `json:"name"`
	Target string `json:"target"`
}

// LoadDefault returns the embedded local manifest catalog used by the MVP.
func LoadDefault() (*Catalog, error) {
	return LoadFromFSDirs(defaultManifestFS, "services", "stacks", "architectures")
}

// LoadFromFS loads Service manifests from a filesystem directory.
func LoadFromFS(fsys fs.FS, dir string) (*Catalog, error) {
	return LoadFromFSDirs(fsys, dir, "", "")
}

// LoadFromFSDirs loads Service, Stack and Architecture manifests from filesystem directories.
func LoadFromFSDirs(fsys fs.FS, servicesDir string, stacksDir string, architecturesDir string) (*Catalog, error) {
	if servicesDir == "" {
		return nil, errors.New("services directory is required")
	}
	servicePaths, err := fs.Glob(fsys, servicesDir+"/*.json")
	if err != nil {
		return nil, err
	}
	if len(servicePaths) == 0 {
		return nil, fmt.Errorf("no service manifests found in %s", servicesDir)
	}
	sort.Strings(servicePaths)

	catalog := &Catalog{Services: make([]Service, 0, len(servicePaths))}
	for _, path := range servicePaths {
		service, err := loadServiceManifest(fsys, path)
		if err != nil {
			return nil, err
		}
		catalog.Services = append(catalog.Services, service)
	}
	if stacksDir != "" {
		stackPaths, err := fs.Glob(fsys, stacksDir+"/*.json")
		if err != nil {
			return nil, err
		}
		sort.Strings(stackPaths)
		catalog.Stacks = make([]Stack, 0, len(stackPaths))
		for _, path := range stackPaths {
			stack, err := loadStackManifest(fsys, path)
			if err != nil {
				return nil, err
			}
			catalog.Stacks = append(catalog.Stacks, stack)
		}
	}
	if architecturesDir != "" {
		architecturePaths, err := fs.Glob(fsys, architecturesDir+"/*.json")
		if err != nil {
			return nil, err
		}
		sort.Strings(architecturePaths)
		catalog.Architectures = make([]Architecture, 0, len(architecturePaths))
		for _, path := range architecturePaths {
			architecture, err := loadArchitectureManifest(fsys, path)
			if err != nil {
				return nil, err
			}
			catalog.Architectures = append(catalog.Architectures, architecture)
		}
	}
	if err := catalog.Validate(); err != nil {
		return nil, err
	}
	return catalog, nil
}

func loadArchitectureManifest(fsys fs.FS, path string) (Architecture, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return Architecture{}, err
	}
	defer file.Close()

	var architecture Architecture
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&architecture); err != nil {
		return Architecture{}, fmt.Errorf("failed to decode architecture manifest %s: %w", path, err)
	}
	return architecture, nil
}

func loadStackManifest(fsys fs.FS, path string) (Stack, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return Stack{}, err
	}
	defer file.Close()

	var stack Stack
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&stack); err != nil {
		return Stack{}, fmt.Errorf("failed to decode stack manifest %s: %w", path, err)
	}
	return stack, nil
}

func loadServiceManifest(fsys fs.FS, path string) (Service, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return Service{}, err
	}
	defer file.Close()

	var service Service
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&service); err != nil {
		return Service{}, fmt.Errorf("failed to decode service manifest %s: %w", path, err)
	}
	return service, nil
}

// Validate checks the catalog invariants required before rendering.
func (c *Catalog) Validate() error {
	seen := make(map[string]struct{}, len(c.Services))
	for _, service := range c.Services {
		if service.APIVersion != APIVersion {
			return errors.New("service has unsupported apiVersion")
		}
		if service.Kind != "Service" {
			return errors.New("catalog item kind must be Service")
		}
		if service.Metadata.Name == "" {
			return errors.New("service metadata.name is required")
		}
		if service.Metadata.Description == "" {
			return errors.New("service metadata.description is required")
		}
		if service.Spec.Image == "" {
			return errors.New("service spec.image is required")
		}
		for _, port := range service.Spec.Ports {
			if port.Target <= 0 {
				return errors.New("service spec.ports.target must be greater than zero")
			}
			if port.Published <= 0 {
				return errors.New("service spec.ports.published must be greater than zero")
			}
		}
		for _, volume := range service.Spec.Volumes {
			if volume.Name == "" {
				return errors.New("service spec.volumes.name is required")
			}
			if volume.Target == "" {
				return errors.New("service spec.volumes.target is required")
			}
		}
		if _, exists := seen[service.Metadata.Name]; exists {
			return errors.New("service names must be unique")
		}
		seen[service.Metadata.Name] = struct{}{}
	}
	serviceNames := seen
	stackSeen := make(map[string]struct{}, len(c.Stacks))
	for _, stack := range c.Stacks {
		if stack.APIVersion != APIVersion {
			return errors.New("stack has unsupported apiVersion")
		}
		if stack.Kind != "Stack" {
			return errors.New("catalog item kind must be Stack")
		}
		if stack.Metadata.Name == "" {
			return errors.New("stack metadata.name is required")
		}
		if stack.Metadata.Description == "" {
			return errors.New("stack metadata.description is required")
		}
		if len(stack.Spec.Services) == 0 {
			return errors.New("stack spec.services is required")
		}
		for _, serviceName := range stack.Spec.Services {
			if serviceName == "" {
				return errors.New("stack spec.services entries must not be empty")
			}
			if _, ok := serviceNames[serviceName]; !ok {
				return fmt.Errorf("stack references unknown service: %s", serviceName)
			}
		}
		if _, exists := stackSeen[stack.Metadata.Name]; exists {
			return errors.New("stack names must be unique")
		}
		stackSeen[stack.Metadata.Name] = struct{}{}
	}
	stackNames := stackSeen
	architectureSeen := make(map[string]struct{}, len(c.Architectures))
	for _, architecture := range c.Architectures {
		if architecture.APIVersion != APIVersion {
			return errors.New("architecture has unsupported apiVersion")
		}
		if architecture.Kind != "Architecture" {
			return errors.New("catalog item kind must be Architecture")
		}
		if architecture.Metadata.Name == "" {
			return errors.New("architecture metadata.name is required")
		}
		if architecture.Metadata.Description == "" {
			return errors.New("architecture metadata.description is required")
		}
		if len(architecture.Spec.Stacks) == 0 && len(architecture.Spec.Profiles) == 0 {
			return errors.New("architecture spec.stacks or spec.profiles is required")
		}
		for _, stackName := range architecture.Spec.Stacks {
			if stackName == "" {
				return errors.New("architecture spec.stacks entries must not be empty")
			}
			if _, ok := stackNames[stackName]; !ok {
				return fmt.Errorf("architecture references unknown stack: %s", stackName)
			}
		}
		for profileName, profile := range architecture.Spec.Profiles {
			if profileName == "" {
				return errors.New("architecture profile name is required")
			}
			if len(profile.Stacks) == 0 {
				return fmt.Errorf("architecture profile %s requires at least one stack", profileName)
			}
			for _, stackName := range profile.Stacks {
				if stackName == "" {
					return errors.New("architecture profile stack entries must not be empty")
				}
				if _, ok := stackNames[stackName]; !ok {
					return fmt.Errorf("architecture references unknown stack: %s", stackName)
				}
			}
		}
		if _, exists := architectureSeen[architecture.Metadata.Name]; exists {
			return errors.New("architecture names must be unique")
		}
		architectureSeen[architecture.Metadata.Name] = struct{}{}
	}
	return nil
}

// ListServices returns services sorted by name.
func (c *Catalog) ListServices() []Service {
	services := append([]Service(nil), c.Services...)
	sort.Slice(services, func(i, j int) bool {
		return services[i].Metadata.Name < services[j].Metadata.Name
	})
	return services
}

// FindService returns a service by name.
func (c *Catalog) FindService(name string) (Service, bool) {
	for _, service := range c.Services {
		if service.Metadata.Name == name {
			return service, true
		}
	}
	return Service{}, false
}

// ListStacks returns stacks sorted by name.
func (c *Catalog) ListStacks() []Stack {
	stacks := append([]Stack(nil), c.Stacks...)
	sort.Slice(stacks, func(i, j int) bool {
		return stacks[i].Metadata.Name < stacks[j].Metadata.Name
	})
	return stacks
}

// FindStack returns a stack by name.
func (c *Catalog) FindStack(name string) (Stack, bool) {
	for _, stack := range c.Stacks {
		if stack.Metadata.Name == name {
			return stack, true
		}
	}
	return Stack{}, false
}

// ListArchitectures returns architectures sorted by name.
func (c *Catalog) ListArchitectures() []Architecture {
	architectures := append([]Architecture(nil), c.Architectures...)
	sort.Slice(architectures, func(i, j int) bool {
		return architectures[i].Metadata.Name < architectures[j].Metadata.Name
	})
	return architectures
}

// FindArchitecture returns an architecture by name.
func (c *Catalog) FindArchitecture(name string) (Architecture, bool) {
	for _, architecture := range c.Architectures {
		if architecture.Metadata.Name == name {
			return architecture, true
		}
	}
	return Architecture{}, false
}

// ResolveStackServices returns Stack Services in manifest order.
func (c *Catalog) ResolveStackServices(stack Stack) ([]Service, error) {
	services := make([]Service, 0, len(stack.Spec.Services))
	ports := map[int]string{}
	for _, serviceName := range stack.Spec.Services {
		service, ok := c.FindService(serviceName)
		if !ok {
			return nil, fmt.Errorf("stack references unknown service: %s", serviceName)
		}
		for _, port := range service.Spec.Ports {
			if owner, exists := ports[port.Published]; exists {
				return nil, fmt.Errorf("port %d is used by both %s and %s", port.Published, owner, service.Metadata.Name)
			}
			ports[port.Published] = service.Metadata.Name
		}
		services = append(services, service)
	}
	return services, nil
}

// ResolveArchitectureStacks returns Architecture Stacks in manifest order.
func (c *Catalog) ResolveArchitectureStacks(architecture Architecture, profile string) ([]Stack, error) {
	stackNames := architecture.Spec.Stacks
	if profile != "" {
		selectedProfile, ok := architecture.Spec.Profiles[profile]
		if !ok {
			return nil, fmt.Errorf("architecture profile not found: %s", profile)
		}
		stackNames = selectedProfile.Stacks
	}
	stacks := make([]Stack, 0, len(stackNames))
	for _, stackName := range stackNames {
		stack, ok := c.FindStack(stackName)
		if !ok {
			return nil, fmt.Errorf("architecture references unknown stack: %s", stackName)
		}
		stacks = append(stacks, stack)
	}
	return stacks, nil
}

// ResolveArchitectureServices returns Architecture Services in deterministic stack/service order.
func (c *Catalog) ResolveArchitectureServices(architecture Architecture, profile string) ([]Service, error) {
	stacks, err := c.ResolveArchitectureStacks(architecture, profile)
	if err != nil {
		return nil, err
	}
	services := make([]Service, 0)
	seenServices := map[string]string{}
	ports := map[int]string{}
	for _, stack := range stacks {
		stackServices, err := c.ResolveStackServices(stack)
		if err != nil {
			return nil, err
		}
		for _, service := range stackServices {
			if owner, exists := seenServices[service.Metadata.Name]; exists {
				return nil, fmt.Errorf("service %s is declared by both %s and %s", service.Metadata.Name, owner, stack.Metadata.Name)
			}
			for _, port := range service.Spec.Ports {
				if owner, exists := ports[port.Published]; exists {
					return nil, fmt.Errorf("port %d is used by both %s and %s", port.Published, owner, service.Metadata.Name)
				}
				ports[port.Published] = service.Metadata.Name
			}
			seenServices[service.Metadata.Name] = stack.Metadata.Name
			services = append(services, service)
		}
	}
	return services, nil
}
