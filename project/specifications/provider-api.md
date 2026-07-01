# Provider API

Conceptual interface:

```go
type Provider interface {
    Name() string
    Search(query string) ([]ProviderResult, error)
    Fetch(ref ProviderRef) (*ProviderMetadata, error)
}
```
