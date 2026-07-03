package catalog

import (
	"testing"
	"testing/fstest"
)

func TestLoadDefault(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	if len(catalog.Services) != 104 {
		t.Fatalf("expected 104 default services, got %d", len(catalog.Services))
	}
	if len(catalog.Stacks) != 5 {
		t.Fatalf("expected 5 default stacks, got %d", len(catalog.Stacks))
	}
	if len(catalog.Architectures) != 1 {
		t.Fatalf("expected 1 default architecture, got %d", len(catalog.Architectures))
	}
}

func TestLoadFromFS(t *testing.T) {
	catalog, err := LoadFromFS(fstest.MapFS{
		"services/postgres.json": serviceManifest("postgres", "postgres:17"),
		"services/valkey.json":   serviceManifest("valkey", "valkey/valkey:8"),
	}, "services")
	if err != nil {
		t.Fatalf("LoadFromFS returned error: %v", err)
	}

	services := catalog.ListServices()
	if len(services) != 2 {
		t.Fatalf("expected 2 services, got %d", len(services))
	}
	if services[0].Metadata.Name != "postgres" {
		t.Fatalf("first service mismatch: got %q", services[0].Metadata.Name)
	}
	if services[1].Metadata.Name != "valkey" {
		t.Fatalf("second service mismatch: got %q", services[1].Metadata.Name)
	}
}

func TestLoadFromFSRejectsEmptyDirectory(t *testing.T) {
	_, err := LoadFromFS(fstest.MapFS{}, "services")
	if err == nil {
		t.Fatal("expected empty directory error")
	}
}

func TestLoadFromFSRejectsInvalidManifest(t *testing.T) {
	_, err := LoadFromFS(fstest.MapFS{
		"services/postgres.json": {Data: []byte(`{"apiVersion":`)},
	}, "services")
	if err == nil {
		t.Fatal("expected invalid manifest error")
	}
}

func TestLoadFromFSRejectsUnknownManifestField(t *testing.T) {
	_, err := LoadFromFS(fstest.MapFS{
		"services/postgres.json": {Data: []byte(`{
			"apiVersion": "devbox/v1",
			"kind": "Service",
			"metadata": {"name": "postgres", "description": "PostgreSQL database"},
			"spec": {"image": "postgres:17"},
			"unexpected": true
		}`)},
	}, "services")
	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestListServicesSortedByName(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	services := catalog.ListServices()
	for i := 1; i < len(services); i++ {
		if services[i-1].Metadata.Name > services[i].Metadata.Name {
			t.Fatalf("services are not sorted at %d: %q > %q", i, services[i-1].Metadata.Name, services[i].Metadata.Name)
		}
	}
}

func TestFindService(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	service, ok := catalog.FindService("postgres")
	if !ok {
		t.Fatal("expected postgres service to exist")
	}
	if service.Spec.Image != "postgres:17" {
		t.Fatalf("postgres image mismatch: got %q", service.Spec.Image)
	}
}

func TestFindImportedService(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	service, ok := catalog.FindService("druid-coordinator")
	if !ok {
		t.Fatal("expected imported druid-coordinator service to exist")
	}
	if service.Spec.Image != "apache/druid:30.0.0" {
		t.Fatalf("druid-coordinator image mismatch: got %q", service.Spec.Image)
	}
}

func TestFindServiceMissing(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	if _, ok := catalog.FindService("missing"); ok {
		t.Fatal("expected missing service not to exist")
	}
}

func TestListStacksSortedByName(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	stacks := catalog.ListStacks()
	names := []string{"django-dev", "fastapi-dev", "keycloak-local", "lakehouse-minimal", "observability-local"}
	for i, want := range names {
		if stacks[i].Metadata.Name != want {
			t.Fatalf("stack %d mismatch: want %q, got %q", i, want, stacks[i].Metadata.Name)
		}
	}
}

func TestFindStack(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	stack, ok := catalog.FindStack("keycloak-local")
	if !ok {
		t.Fatal("expected keycloak-local stack to exist")
	}
	if len(stack.Spec.Services) != 2 {
		t.Fatalf("expected 2 services, got %d", len(stack.Spec.Services))
	}
}

func TestFindStackMissing(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	if _, ok := catalog.FindStack("missing"); ok {
		t.Fatal("expected missing stack not to exist")
	}
}

func TestListArchitecturesSortedByName(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	architectures := catalog.ListArchitectures()
	if len(architectures) != 1 {
		t.Fatalf("expected 1 architecture, got %d", len(architectures))
	}
	if architectures[0].Metadata.Name != "lakehouse-minimal" {
		t.Fatalf("architecture mismatch: got %q", architectures[0].Metadata.Name)
	}
}

func TestFindArchitecture(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	architecture, ok := catalog.FindArchitecture("lakehouse-minimal")
	if !ok {
		t.Fatal("expected lakehouse-minimal architecture to exist")
	}
	if len(architecture.Spec.Stacks) != 1 {
		t.Fatalf("expected 1 stack, got %d", len(architecture.Spec.Stacks))
	}
}

func TestFindArchitectureMissing(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	if _, ok := catalog.FindArchitecture("missing"); ok {
		t.Fatal("expected missing architecture not to exist")
	}
}

func TestResolveStackServices(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	stack, ok := catalog.FindStack("keycloak-local")
	if !ok {
		t.Fatal("expected keycloak-local stack")
	}

	services, err := catalog.ResolveStackServices(stack)
	if err != nil {
		t.Fatalf("ResolveStackServices returned error: %v", err)
	}
	if services[0].Metadata.Name != "postgres" {
		t.Fatalf("first service mismatch: got %q", services[0].Metadata.Name)
	}
	if services[1].Metadata.Name != "keycloak" {
		t.Fatalf("second service mismatch: got %q", services[1].Metadata.Name)
	}
}

func TestResolveStackServicesDetectsPortConflict(t *testing.T) {
	catalog := &Catalog{
		Services: []Service{
			validService(func(service *Service) {
				service.Metadata.Name = "postgres-a"
				service.Spec.Ports = []Port{{Target: 5432, Published: 5432}}
			}),
			validService(func(service *Service) {
				service.Metadata.Name = "postgres-b"
				service.Spec.Ports = []Port{{Target: 5432, Published: 5432}}
			}),
		},
	}
	stack := Stack{
		APIVersion: APIVersion,
		Kind:       "Stack",
		Metadata:   Metadata{Name: "conflict", Description: "conflict stack"},
		Spec:       StackSpec{Services: []string{"postgres-a", "postgres-b"}},
	}

	if _, err := catalog.ResolveStackServices(stack); err == nil {
		t.Fatal("expected port conflict")
	}
}

func TestResolveArchitectureStacks(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	architecture, ok := catalog.FindArchitecture("lakehouse-minimal")
	if !ok {
		t.Fatal("expected lakehouse-minimal architecture")
	}

	stacks, err := catalog.ResolveArchitectureStacks(architecture, "")
	if err != nil {
		t.Fatalf("ResolveArchitectureStacks returned error: %v", err)
	}
	if len(stacks) != 1 || stacks[0].Metadata.Name != "lakehouse-minimal" {
		t.Fatalf("unexpected stacks: %#v", stacks)
	}
}

func TestResolveArchitectureStacksByProfile(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	architecture, ok := catalog.FindArchitecture("lakehouse-minimal")
	if !ok {
		t.Fatal("expected lakehouse-minimal architecture")
	}

	stacks, err := catalog.ResolveArchitectureStacks(architecture, "minimal")
	if err != nil {
		t.Fatalf("ResolveArchitectureStacks returned error: %v", err)
	}
	if len(stacks) != 1 || stacks[0].Metadata.Name != "lakehouse-minimal" {
		t.Fatalf("unexpected stacks: %#v", stacks)
	}
}

func TestResolveArchitectureServices(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	architecture, ok := catalog.FindArchitecture("lakehouse-minimal")
	if !ok {
		t.Fatal("expected lakehouse-minimal architecture")
	}

	services, err := catalog.ResolveArchitectureServices(architecture, "")
	if err != nil {
		t.Fatalf("ResolveArchitectureServices returned error: %v", err)
	}
	names := []string{"minio", "trino-trino-coordinator", "pyspark"}
	if len(services) != len(names) {
		t.Fatalf("expected %d services, got %d", len(names), len(services))
	}
	for i, want := range names {
		if services[i].Metadata.Name != want {
			t.Fatalf("service %d mismatch: want %q, got %q", i, want, services[i].Metadata.Name)
		}
	}
}

func TestResolveArchitectureServicesDetectsDuplicateService(t *testing.T) {
	catalog := &Catalog{
		Services: []Service{validService(nil)},
		Stacks: []Stack{
			validStack(func(stack *Stack) { stack.Metadata.Name = "stack-a" }),
			validStack(func(stack *Stack) { stack.Metadata.Name = "stack-b" }),
		},
		Architectures: []Architecture{
			validArchitecture(func(architecture *Architecture) {
				architecture.Spec.Stacks = []string{"stack-a", "stack-b"}
			}),
		},
	}

	if _, err := catalog.ResolveArchitectureServices(catalog.Architectures[0], ""); err == nil {
		t.Fatal("expected duplicate service error")
	}
}

func TestResolveArchitectureStacksRejectsUnknownProfile(t *testing.T) {
	catalog, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	architecture, ok := catalog.FindArchitecture("lakehouse-minimal")
	if !ok {
		t.Fatal("expected lakehouse-minimal architecture")
	}

	if _, err := catalog.ResolveArchitectureStacks(architecture, "missing"); err == nil {
		t.Fatal("expected unknown profile error")
	}
}

func TestResolveArchitectureServicesDetectsCrossStackPortConflict(t *testing.T) {
	catalog := &Catalog{
		Services: []Service{
			validService(func(service *Service) {
				service.Metadata.Name = "service-a"
				service.Spec.Ports = []Port{{Target: 8080, Published: 8080}}
			}),
			validService(func(service *Service) {
				service.Metadata.Name = "service-b"
				service.Spec.Ports = []Port{{Target: 8080, Published: 8080}}
			}),
		},
		Stacks: []Stack{
			validStack(func(stack *Stack) {
				stack.Metadata.Name = "stack-a"
				stack.Spec.Services = []string{"service-a"}
			}),
			validStack(func(stack *Stack) {
				stack.Metadata.Name = "stack-b"
				stack.Spec.Services = []string{"service-b"}
			}),
		},
		Architectures: []Architecture{
			validArchitecture(func(architecture *Architecture) {
				architecture.Spec.Stacks = []string{"stack-a", "stack-b"}
				architecture.Spec.Profiles = nil
			}),
		},
	}

	if _, err := catalog.ResolveArchitectureServices(catalog.Architectures[0], ""); err == nil {
		t.Fatal("expected port conflict error")
	}
}

func TestValidateRejectsUnsupportedAPIVersion(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.APIVersion = "devbox/v2"
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsWrongKind(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Kind = "Stack"
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsMissingName(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Metadata.Name = ""
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsMissingDescription(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Metadata.Description = ""
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsMissingImage(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Spec.Image = ""
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsDuplicateNames(t *testing.T) {
	service := validService(nil)
	catalog := &Catalog{Services: []Service{service, service}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsInvalidPortTarget(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Spec.Ports = []Port{{Target: 0, Published: 5432}}
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsInvalidPortPublished(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Spec.Ports = []Port{{Target: 5432, Published: 0}}
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsMissingVolumeName(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Spec.Volumes = []Volume{{Target: "/data"}}
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsMissingVolumeTarget(t *testing.T) {
	catalog := &Catalog{Services: []Service{validService(func(service *Service) {
		service.Spec.Volumes = []Volume{{Name: "data"}}
	})}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsInvalidStack(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Stack)
	}{
		{name: "apiVersion", change: func(stack *Stack) { stack.APIVersion = "devbox/v2" }},
		{name: "kind", change: func(stack *Stack) { stack.Kind = "Service" }},
		{name: "name", change: func(stack *Stack) { stack.Metadata.Name = "" }},
		{name: "description", change: func(stack *Stack) { stack.Metadata.Description = "" }},
		{name: "services", change: func(stack *Stack) { stack.Spec.Services = nil }},
		{name: "empty service", change: func(stack *Stack) { stack.Spec.Services = []string{""} }},
		{name: "unknown service", change: func(stack *Stack) { stack.Spec.Services = []string{"missing"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stack := validStack(test.change)
			catalog := &Catalog{Services: []Service{validService(nil)}, Stacks: []Stack{stack}}
			if err := catalog.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateRejectsDuplicateStacks(t *testing.T) {
	stack := validStack(nil)
	catalog := &Catalog{Services: []Service{validService(nil)}, Stacks: []Stack{stack, stack}}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRejectsInvalidArchitecture(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Architecture)
	}{
		{name: "apiVersion", change: func(architecture *Architecture) { architecture.APIVersion = "devbox/v2" }},
		{name: "kind", change: func(architecture *Architecture) { architecture.Kind = "Service" }},
		{name: "name", change: func(architecture *Architecture) { architecture.Metadata.Name = "" }},
		{name: "description", change: func(architecture *Architecture) { architecture.Metadata.Description = "" }},
		{name: "empty", change: func(architecture *Architecture) { architecture.Spec.Stacks = nil; architecture.Spec.Profiles = nil }},
		{name: "unknown stack", change: func(architecture *Architecture) { architecture.Spec.Stacks = []string{"missing"} }},
		{name: "empty stack", change: func(architecture *Architecture) { architecture.Spec.Stacks = []string{""} }},
		{name: "empty profile", change: func(architecture *Architecture) {
			architecture.Spec.Stacks = nil
			architecture.Spec.Profiles = map[string]ArchitectureProfile{"minimal": {}}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			architecture := validArchitecture(test.change)
			catalog := &Catalog{
				Services:      []Service{validService(nil)},
				Stacks:        []Stack{validStack(nil)},
				Architectures: []Architecture{architecture},
			}
			if err := catalog.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateRejectsDuplicateArchitectures(t *testing.T) {
	architecture := validArchitecture(nil)
	catalog := &Catalog{
		Services:      []Service{validService(nil)},
		Stacks:        []Stack{validStack(nil)},
		Architectures: []Architecture{architecture, architecture},
	}

	if err := catalog.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func validService(change func(*Service)) Service {
	service := Service{
		APIVersion: APIVersion,
		Kind:       "Service",
		Metadata: Metadata{
			Name:        "postgres",
			Description: "PostgreSQL database",
		},
		Spec: ServiceSpec{Image: "postgres:17"},
	}
	if change != nil {
		change(&service)
	}
	return service
}

func validStack(change func(*Stack)) Stack {
	stack := Stack{
		APIVersion: APIVersion,
		Kind:       "Stack",
		Metadata: Metadata{
			Name:        "dev",
			Description: "Development stack",
		},
		Spec: StackSpec{Services: []string{"postgres"}},
	}
	if change != nil {
		change(&stack)
	}
	return stack
}

func validArchitecture(change func(*Architecture)) Architecture {
	architecture := Architecture{
		APIVersion: APIVersion,
		Kind:       "Architecture",
		Metadata: Metadata{
			Name:        "lakehouse-minimal",
			Description: "Minimal local lakehouse architecture",
		},
		Spec: ArchitectureSpec{
			Stacks: []string{"dev"},
			Profiles: map[string]ArchitectureProfile{
				"minimal": {Stacks: []string{"dev"}},
			},
		},
	}
	if change != nil {
		change(&architecture)
	}
	return architecture
}

func serviceManifest(name string, image string) *fstest.MapFile {
	body := `{
		"apiVersion": "devbox/v1",
		"kind": "Service",
		"metadata": {
			"name": "` + name + `",
			"description": "` + name + ` service"
		},
		"spec": {
			"image": "` + image + `"
		}
	}`
	return &fstest.MapFile{Data: []byte(body)}
}
