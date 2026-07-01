# Renderer API

Conceptual interface:

```go
type Renderer interface {
    Name() string
    Supports(target Target) bool
    Render(graph SolutionGraph, options RenderOptions) ([]Artifact, error)
}
```
