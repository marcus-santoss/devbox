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
	if len(catalog.Stacks) != 4 {
		t.Fatalf("expected 4 default stacks, got %d", len(catalog.Stacks))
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
	names := []string{"django-dev", "fastapi-dev", "keycloak-local", "observability-local"}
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
