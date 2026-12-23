# Repository Instructions

This Go service exposes Thragg knowledge search via MCP. Keep changes small and consistent with the existing structure.

- `cmd/server` contains the entrypoint.
- `internal/app` loads configuration and wires dependencies. Update `.env.template` and `README.md` when adding configuration.
- `internal/core` defines client-facing knowledge base and search models.
- `internal/clients` owns HTTP adapters for rag-manager and rag-search-engine.
- `internal/server` registers MCP tools using the official Go SDK, serves Streamable HTTP, and manages server shutdown.
- `internal/heartbeat` and `pkg/probes` expose app health. Readiness tracks upstream availability without invoking embedding generation.
- `internal/logger` provides JSON slog logging. Do not log source credentials or request bodies.
- `internal/build` holds build metadata injected through Docker build flags.

Keep the MCP service stateless. Keep upstream protocol handling in the client adapters. Return MCP tool errors for upstream failures. Avoid returning source credentials and internal storage configuration to MCP clients.

For changes to tool contracts, update the README and focused MCP protocol tests. Before finishing, run:

```sh
make format
make test
make lint
```

CI and tagged releases use `k8s-runners` and BuildKit. The Kubernetes base in `deploy/` uses the `rag-mcp-service-system` namespace, with the image selected in a Kustomize overlay.
