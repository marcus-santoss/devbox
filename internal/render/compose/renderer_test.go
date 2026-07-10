package compose

import (
	"os"
	"strings"
	"testing"

	"devbox/internal/catalog"
)

func TestRenderServicePostgresGolden(t *testing.T) {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	service, ok := catalog.FindService("postgres")
	if !ok {
		t.Fatal("expected postgres service to exist")
	}

	got := RenderService(service)
	wantBytes, err := os.ReadFile("../../../testdata/compose/postgres.yaml")
	if err != nil {
		t.Fatalf("failed to read golden file: %v", err)
	}
	want := string(wantBytes)

	if got != want {
		t.Fatalf("rendered compose mismatch:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestRenderServiceWithoutOptionalSections(t *testing.T) {
	service := catalog.Service{
		Metadata: catalog.Metadata{Name: "valkey"},
		Spec: catalog.ServiceSpec{
			Image: "valkey/valkey:8",
		},
	}

	got := RenderService(service)
	want := "services:\n  valkey:\n    image: valkey/valkey:8\n"
	if got != want {
		t.Fatalf("rendered compose mismatch: want %q, got %q", want, got)
	}
}

func TestRenderServiceWithBindMountDoesNotDeclareNamedVolume(t *testing.T) {
	service := catalog.Service{
		Metadata: catalog.Metadata{Name: "postgres"},
		Spec: catalog.ServiceSpec{
			Image: "postgres:17",
			Volumes: []catalog.Volume{
				{LocalPath: "$PWD/data", ContainerPath: "/var/lib/postgresql/data"},
			},
		},
	}

	got := RenderService(service)
	if !strings.Contains(got, "- $PWD/data:/var/lib/postgresql/data") {
		t.Fatalf("expected bind mount in compose, got %q", got)
	}
	if strings.Contains(got, "\nvolumes:\n") {
		t.Fatalf("did not expect named volumes section, got %q", got)
	}
}

func TestRenderDefaultCatalogServices(t *testing.T) {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}

	for _, service := range catalog.ListServices() {
		got := RenderService(service)
		required := []string{
			"services:\n",
			"  " + service.Metadata.Name + ":\n",
			"    image: " + service.Spec.Image + "\n",
		}
		for _, text := range required {
			if !strings.Contains(got, text) {
				t.Fatalf("expected rendered %s compose to contain %q, got %q", service.Metadata.Name, text, got)
			}
		}
	}
}

func TestRenderStack(t *testing.T) {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	stack, ok := catalog.FindStack("keycloak")
	if !ok {
		t.Fatal("expected keycloak stack to exist")
	}
	services, err := catalog.ResolveStackServices(stack)
	if err != nil {
		t.Fatalf("ResolveStackServices returned error: %v", err)
	}
	got := RenderStack(services)
	wantBytes, err := os.ReadFile("../../../testdata/compose/keycloak.yaml")
	if err != nil {
		t.Fatalf("failed to read golden file: %v", err)
	}
	want := string(wantBytes)

	if got != want {
		t.Fatalf("rendered stack compose mismatch:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestRenderArchitecture(t *testing.T) {
	catalog, err := catalog.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault returned error: %v", err)
	}
	architecture, ok := catalog.FindArchitecture("lakehouse")
	if !ok {
		t.Fatal("expected lakehouse architecture to exist")
	}
	services, err := catalog.ResolveArchitectureServices(architecture, "")
	if err != nil {
		t.Fatalf("ResolveArchitectureServices returned error: %v", err)
	}

	got := RenderArchitecture(services)
	if !strings.Contains(got, "  minio:\n") {
		t.Fatalf("expected rendered architecture to contain minio, got %q", got)
	}
	if !strings.Contains(got, "  trino-trino-coordinator:\n") {
		t.Fatalf("expected rendered architecture to contain trino, got %q", got)
	}
	if !strings.Contains(got, "  pyspark:\n") {
		t.Fatalf("expected rendered architecture to contain pyspark, got %q", got)
	}
}
