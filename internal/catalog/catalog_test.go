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
