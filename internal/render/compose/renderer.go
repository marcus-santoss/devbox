package compose

import (
	"fmt"
	"sort"
	"strings"

	"devbox/internal/catalog"
)

// RenderService renders one DevBox Service as Docker Compose YAML.
func RenderService(service catalog.Service) string {
	name := service.Metadata.Name
	var b strings.Builder

	b.WriteString("services:\n")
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
			b.WriteString(fmt.Sprintf("      - %s:%s\n", volume.Name, volume.Target))
		}
		b.WriteString("\nvolumes:\n")
		for _, volume := range service.Spec.Volumes {
			b.WriteString(fmt.Sprintf("  %s: {}\n", volume.Name))
		}
	}

	return b.String()
}
