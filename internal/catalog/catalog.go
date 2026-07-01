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

//go:embed services/*.json
var defaultManifestFS embed.FS

// Catalog contains the local DevBox service catalog.
type Catalog struct {
	Services []Service `json:"services"`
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
	return LoadFromFS(defaultManifestFS, "services")
}

// LoadFromFS loads Service manifests from a filesystem directory.
func LoadFromFS(fsys fs.FS, dir string) (*Catalog, error) {
	paths, err := fs.Glob(fsys, dir+"/*.json")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no service manifests found in %s", dir)
	}
	sort.Strings(paths)

	catalog := &Catalog{Services: make([]Service, 0, len(paths))}
	for _, path := range paths {
		service, err := loadServiceManifest(fsys, path)
		if err != nil {
			return nil, err
		}
		catalog.Services = append(catalog.Services, service)
	}
	if err := catalog.Validate(); err != nil {
		return nil, err
	}
	return catalog, nil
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
