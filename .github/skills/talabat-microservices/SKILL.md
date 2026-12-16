---
name: talabat-microservices
description: Use for any Talabat service, common module, gRPC, protobuf, configuration, database, event, authentication, storage, frontend, or mobile change.
---

# Talabat Microservices Skill

Read `AGENTS.md` and `.github/copilot-instructions.md` before implementation.

## Required execution

1. Classify the task.
2. Inspect the owning service and nearest existing pattern.
3. Search before creating shared helpers.
4. Trace all contract and deployment surfaces.
5. Implement the complete behavior, not a partial demo.
6. Test the smallest affected surface.
7. Expand validation only when needed.
8. Review the final diff.

## Service checklist

- Independent Go module.
- Registered in `go.work`.
- `config.yaml`.
- Service-owned database.
- Domain proto contract.
- gRPC server.
- Server, service, repository, and model separation.
- Recovery, logger, auth, timeout, trace, and applicable Casbin interceptors.
- Zap structured logging.
- Viper configuration.
- Common module reuse.
- Dev local upload or prod CDN behavior as appropriate.
- Focused tests.
- Events use `common/buffer.Broker`; event payloads live in `common/buffer/events.go`.
- Consumers are idempotent and acknowledge only after successful processing.
- Broker SDK imports occur only inside `common/buffer`.
- Every protected RPC requires JWT plus Casbin authorization.
- Create, update, delete, and read are separate permissions; unknown RPCs deny by default.
- Missing policy mapping, unavailable enforcer, and policy errors must fail closed.
- Sensitive object ownership and tenant checks remain in the owning service.
- Web, mobile, and MCP permissions do not replace backend authorization.

## Contract impact

Before adding an RPC or field, verify:

- package name;
- field numbers;
- field types;
- reserved numbers;
- existing generated clients;
- server methods;
- website call sites;
- iOS call sites;
- gateway routing.

Never edit generated output manually.

## Completion checklist

- Proto compatible.
- No HTTP between services.
- No cross-service database access.
- No secrets.
- `go.work` valid.
- Test/build output recorded.
- Web and iOS impact stated.
