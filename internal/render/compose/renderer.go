package compose

import (
	"fmt"
	"sort"
	"strings"

	"devbox/internal/catalog"
)

// RenderService renders one DevBox Service as Docker Compose YAML.
func RenderService(service catalog.Service) string {
	return renderServices([]catalog.Service{service})
}

// RenderStack renders a resolved Stack as Docker Compose YAML.
func RenderStack(services []catalog.Service) string {
	return renderServices(services)
}

// RenderArchitecture renders a resolved Architecture as Docker Compose YAML.
func RenderArchitecture(services []catalog.Service) string {
	return renderServices(services)
}

func renderServices(services []catalog.Service) string {
	var b strings.Builder
	b.WriteString("services:\n")
	for _, service := range services {
		renderService(&b, service)
	}

	volumes := uniqueVolumes(services)
	if len(volumes) > 0 {
		b.WriteString("\nvolumes:\n")
		for _, volume := range volumes {
			b.WriteString(fmt.Sprintf("  %s: {}\n", volume))
		}
	}

	return b.String()
}

func renderService(b *strings.Builder, service catalog.Service) {
	name := service.Metadata.Name
	b.WriteString(fmt.Sprintf("  %s:\n", name))
	b.WriteString(fmt.Sprintf("    image: %s\n", service.Spec.Image))

	if len(service.Spec.Ports) > 0 {
		b.WriteString("    ports:\n")
		for _, port := range service.Spec.Ports {
			b.WriteString(fmt.Sprintf("      - \"%d:%d\"\n", port.Published, port.Target))
		}
	}

	if len(service.Spec.Env) > 0 {
		b.WriteString("    environment:\n")
		keys := make([]string, 0, len(service.Spec.Env))
		for key := range service.Spec.Env {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			b.WriteString(fmt.Sprintf("      %s: \"%s\"\n", key, service.Spec.Env[key]))
		}
	}

	if len(service.Spec.Volumes) > 0 {
		b.WriteString("    volumes:\n")
		for _, volume := range service.Spec.Volumes {
			b.WriteString(fmt.Sprintf("      - %s:%s\n", volume.Source(), volume.Destination()))
		}
	}
}

func uniqueVolumes(services []catalog.Service) []string {
	seen := map[string]struct{}{}
	var volumes []string
	for _, service := range services {
		for _, volume := range service.Spec.Volumes {
			if !volume.IsNamed() {
				continue
			}
			if _, ok := seen[volume.Name]; ok {
				continue
			}
			seen[volume.Name] = struct{}{}
			volumes = append(volumes, volume.Name)
		}
	}
	sort.Strings(volumes)
	return volumes
}
