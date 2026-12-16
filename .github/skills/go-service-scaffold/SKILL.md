---
name: go-service-scaffold
description: Use when creating or restructuring a Go microservice in this repository.
---

# Go Service Scaffold Skill

## Required files

Create or verify:

- `go.mod`
- `config.yaml`
- `config.prod.yaml` if deployment configuration is in scope
- `main.go`
- `api/v1/{name}.proto`
- `internal/server`
- `internal/service`
- `internal/repository`
- `internal/model`
- `internal/middleware`
- `config`
- `logger`
- `upload`

Add the module to `go.work`.

## Required wiring

- Viper config loader.
- Zap logger.
- GORM initialization through `common/db`.
- Redis initialization through `common/cache` when required.
- gRPC listener.
- gRPC interceptors.
- JWT validation.
- Casbin authorization on every protected RPC.
- Separate `create`, `update`, and `delete` permissions; `read` for read RPCs.
- Exact-method public allowlist only, with a reason; no wildcard bypass.
- Fail-closed behavior when JWT or policy infrastructure is unavailable.
- Health registration.
- Graceful shutdown.
- Domain repository interface.
- Domain service implementation.
- Proto server implementation.
- Buffer subscriptions or publishers only for required events.
- Storage use only through `upload` or `common/storage`.

## Forbidden shortcuts

- No REST business endpoints.
- No direct database access to another service.
- No service importing another service's `internal`.
- No broker SDK in service code.
- No provider SDK in service code.
- No secrets in source.
- No generated files manually maintained.
- No mutation RPC without its own permission and positive/negative tests.

## Minimum verification

Run:

```bash
go work sync
go test ./services/{name}/...
go build ./services/{name}/...
make proto-check
```
