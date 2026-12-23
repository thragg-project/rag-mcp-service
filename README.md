# Thragg MCP service

MCP entrypoint for agents searching Thragg knowledge bases. Uses the official Go MCP SDK and Streamable HTTP at `/mcp`, with stateless request handling for Kubernetes replicas.

## Tools

| Tool | Arguments | Result |
| --- | --- | --- |
| `list_knowledge_bases` | `{}` | Project-linked storages from rag-manager, with `storage_id`, `project_id`, `name`, and `description` when available. |
| `search` | `query`, `storage_ids`, optional `limit` | Search-engine results grouped by storage ID, including fragment ID, relevance score, and matched text. |

The current rag-manager API associates one storage with each project and provides its project name. Source credentials and internal storage metadata are omitted from tool responses. Authentication and per-user access checks are deferred for this internal MVP. The service should be accessible only within a trusted environment until authorization is implemented.

## Configuration

| Variable | Default |
| --- | --- |
| `SERVER_HOST` | `127.0.0.1` |
| `SERVER_API_PORT` | `8000` |
| `SERVER_HEALTHCHECK_PORT` | `8081` |
| `LOGGER_LEVEL` | `info` |
| `RAG_MANAGER_URL` | Required, base URL without `/api/v1` |
| `RAG_SEARCH_ENGINE_URL` | Required, base URL without `/api/v1` |
| `UPSTREAM_TIMEOUT` | `30s` |

The probe server exposes `/livez` and `/readyz`. Readiness checks the rag-manager projects endpoint and search-engine TCP connectivity without generating embeddings.

## Local run

Requires Go 1.27 and access to both upstream services. With the existing Thragg Kubernetes cluster, start each port forward in a separate terminal.

```sh
kubectl -n rag-manager-system port-forward svc/rag-manager 18080:8000
```

```sh
kubectl -n rag-search-engine-system port-forward svc/rag-search-engine 18081:8000
```

Then run the service locally.

```sh
cp .env.template .env
set -a
. ./.env
set +a
go run ./cmd/server
```

For Codex CLI, register the Streamable HTTP endpoint.

```sh
codex mcp add thragg --url http://127.0.0.1:8000/mcp
```

A compatible MCP client can discover the tools and call `search` with arguments such as:

```json
{"query":"How do I reset my password?","storage_ids":[3],"limit":3}
```

Choose the actual storage IDs from `list_knowledge_bases`.

## Development

```sh
make format
make test
make lint
```

The tests exercise tool discovery and invocation over Streamable HTTP, upstream requests, and error handling. The Docker image uses the service's own Go binary. Kubernetes base manifests use `rag-mcp-service-system` and configure the two internal upstream URLs. Select the image in the deployment overlay. Git tag releases use the organization BuildKit runner and the repository's Docker Hub configuration.
