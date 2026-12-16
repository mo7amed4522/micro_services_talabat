# AGENTS.md — Talabat Microservices Platform

## 1. Authority and precedence

These instructions apply to every human-facing and automated coding task performed in this repository.

They are mandatory for Copilot, agents, plugins, scripts, linters, code generation, pull request automation, and future sessions. Repository instructions override convenience, speed, local habits, and assumptions from a framework tutorial.

When instructions conflict:

1. A direct safety or security rule wins.
2. `.github/copilot-instructions.md` wins over chat-only instructions.
3. This file and domain-specific `AGENTS.md` files apply to every task.
4. Existing public proto contracts have precedence over implementation convenience.
5. The current Makefile and `go.work` are authoritative build definitions.

Do not infer permission from silence. If a requested change conflicts with these rules, stop, explain the conflict, and offer a compliant alternative.

## 2. Project mission

Talabat is a production-oriented microservices platform for public customers, vendors, administrators, employees, and internal operations.

The platform consists of:

- 15 Go microservices.
- A shared Go `common` module.
- Shared and domain-owned proto3 contracts.
- Three independent web applications.
- An iOS application consuming generated Swift contracts.
- Redis, GORM databases, broker abstractions, object storage, JWT, Casbin, and Zap.

Every change must preserve independent deployment. Do not create shared mutable state, direct database access across services, or service-to-service HTTP calls.

## 3. Mandatory technology versions

Use the declared versions unless the user explicitly approves a dependency modernization.

Backend:

- Go 1.23 or the exact newer version approved for the repository.
- Gin 1.10.0.
- GORM 1.25.12.
- Casbin 2.103.0.
- Viper 1.19.0.
- Zap 1.27.0.
- Redis Go 9.7.0.
- JWT 5.2.2.
- gRPC and protobuf proto3.

Frontend:

- Public website: Next.js App Router and Tailwind CSS v4.
- Admin and vendor websites: Vue 3.5.7, Composition API, Vite 6.2.3, Pinia 2.2.2, Element Plus 2.10.2, UnoCSS 66.4.2, Vue Router 4.4.3, Axios 1.8.2, ECharts 5.5.1, VueUse, and Tailwind CSS v4.
- No Vue Options API.
- No Tailwind v3 or older.

Mobile:

- iOS Swift only.
- Generated proto clients are the public mobile boundary.
- Never hand-edit generated Swift files.

## 4. Before any implementation

Before changing code, an agent must:

1. Read this file.
2. Read `.github/copilot-instructions.md`.
3. Inspect the relevant domain and nearest existing implementation.
4. Classify the task:
   - new service;
   - new RPC;
   - existing RPC change;
   - database/model/repository change;
   - configuration change;
   - frontend change;
   - mobile generation;
   - infrastructure or build change;
   - bug fix;
   - test or documentation change.
5. Search for existing helpers before creating a utility.
6. Identify impact on:
   - proto contracts;
   - generated Go/TypeScript/Swift clients;
   - `go.work`;
   - common modules;
   - database ownership;
   - JWT and authorization;
   - event consumers;
   - web applications;
   - iOS applications;
   - observability;
   - storage;
   - deployment configuration.
7. Read and preserve the smallest complete set of affected files.
8. Produce a plan before editing, except for a trivial lookup or explicitly requested explanation.

## 5. Repository layout

The repository root must retain:

```text
talabat/
├── go.work
├── go.work.sum
├── Makefile
├── .gitignore
├── AGENTS.md
├── common/
├── proto/
├── services/
├── web/
├── mobile/
└── .github/
```

Every service must be an independent Go module under `services/{name}`.

A service must follow this layout:

```text
services/{name}/
├── go.mod
├── config.yaml
├── config.prod.yaml
├── main.go
├── api/
│   └── v1/
│       ├── {name}.proto
│       └── gen/
├── internal/
│   ├── server/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── middleware/
├── config/
├── logger/
└── upload/
```

The upload folder is development-only and git-ignored.

## 6. Service boundaries

The domain owner list is fixed:

1. `auth`: users, credentials, JWT issuance, refresh, and validation.
2. `customer`: customer profiles and customer-domain operations.
3. `vendor`: vendor profiles and vendor-domain operations.
4. `admin`: administrators and RBAC policy ownership.
5. `employee`: employee records.
6. `department`: organizational structure.
7. `crm`: customer relationships and CRM operations.
8. `hr`: human resources.
9. `content`: CMS and content.
10. `product`: product catalog.
11. `inventory`: stock and availability.
12. `payment`: payment attempts and payment status.
13. `accountant`: accounting and financial records.
14. `analysis`: dashboards and aggregated analytics.
15. `upload`: the only owner of storage operations and upload delivery.

Do not place a domain operation in a service merely to minimize RPC calls. Each service owns its schema and writes only its own database.

Cross-service reads must use a domain RPC or an explicitly owned event projection. Direct database imports and cross-service GORM connections are forbidden.

## 7. Inter-service communication

The only allowed transport for service-to-service business communication is gRPC with proto3 contracts.

Forbidden:

- REST calls between backend services.
- Ad-hoc JSON over HTTP.
- Direct broker SDK use in service code.
- Direct GORM access to another service schema.
- gRPC-generated files modified manually.
- Hidden RPCs or undocumented fields.

Allowed HTTP surfaces:

- grpc-web or HTTP/2 proxy/edge transport.
- Health checks.
- Metrics or tracing endpoints.
- Documentation endpoints.
- CDN/local-storage delivery implemented by the upload service.

No HTTP REST endpoint may implement business logic.

## 8. Proto3 contract rules

Every domain RPC contract must:

- Use `proto3`.
- Use `talabat.{domain}.v1` package naming.
- Live at `services/{name}/api/v1/{name}.proto`.
- Include CRUD operations where applicable.
- Include `List` with pagination.
- Include `GetByID`.
- Have an explicit Go package option.
- Preserve source compatibility with existing clients.

Backward compatibility is mandatory:

- Never change a field number.
- Never change a field type.
- Never reuse a removed field number.
- Never rename an existing message or RPC that clients depend on.
- Never remove a field without reserving its number and name.
- Never change the Go, TypeScript, or Swift public package unexpectedly.
- Add new fields only with new field numbers.
- Mark newly optional scalar fields with `optional` only when presence semantics matter.
- Use a breaking v2 package/service only for an explicitly approved breaking contract.

When a proto changes:

1. Prove compatibility with existing fields and RPC names.
2. Generate Go, TypeScript, and Swift clients.
3. Update all directly affected server implementations.
4. Update all affected web and iOS call sites.
5. Run `make proto-check`.
6. Run the focused service tests.
7. Document migration if generated clients are affected.

Never manually edit files under `api/v1/gen`, `proto/**/*.pb.go`, or `mobile/ios` generated output.

## 9. gRPC server requirements

Every service must expose:

- A gRPC server.
- A registered domain service implementation.
- Graceful startup and shutdown.
- Health registration.
- `Recovery`, `Logger`, `Auth`, `Trace`, `Timeout`, and applicable Casbin interceptors.
- Structured logs.
- Context propagation.
- Explicit status codes instead of ad-hoc errors.

The server must not:

- Panic across RPC boundaries.
- Swallow cancellation.
- Use `context.Background()` in an RPC.
- Ignore deadlines or stream errors.
- Return raw database errors to clients.
- Leak passwords, JWT secrets, DSNs, or internal stack traces.

Use typed domain errors mapped by `common/errs` into gRPC status codes.

## 10. Authentication and authorization

JWT is issued by `auth`.

Required claims:

- `sub`: user ID.
- `role`: principal role.
- `scope`: authorization scope.
- `iss`: issuer.
- `exp`: expiration.
- `iat`: issued-at time.
- `jti`: unique token ID.

Every service must validate authentication metadata through `common/interceptor`.

Use short-lived access tokens and explicitly handled refresh tokens.

Never:

- Store raw passwords.
- Log tokens or secrets.
- Accept unsigned or unverified JWT values.
- Trust role claims without issuer and signature validation.
- Put secrets in proto files or source.
- Commit `.env`, PEM, key, or config override files.
- Disable validation in production.

Casbin policy ownership belongs to `admin`. Other services use `common/middleware` to load and enforce applicable policies. Do not duplicate Casbin policy logic across services.

### Mandatory permission enforcement

Authorization is mandatory for every protected operation in every backend service and application. Being logged in is not permission to perform an operation.

- Every business gRPC method must pass authentication and authorization interceptors. A method may be public only through an explicit, exact-method allowlist documented with its reason. Wildcard or prefix-based public exceptions are forbidden.
- Every `Create*`, `Update*`, and `Delete*` RPC must require its own matching Casbin action (`create`, `update`, or `delete`) on its owning domain resource. Permission to create does not grant update or delete.
- Read RPCs must require `read` permission. Non-CRUD RPCs require an explicit permission mapping; unknown methods must deny by default.
- Resolve each permission as `(principal role, domain resource, action)`. Use authenticated JWT claims; never accept role, user ID, resource, or action supplied by an untrusted request body or query string.
- Run authorization before business logic or repository access. Sensitive object ownership and tenant boundaries must also be verified in the service layer; a role-level allow is not sufficient for object-level access.
- If JWT verification, Casbin policy loading, the enforcer, or permission mapping is missing or fails, deny the operation. Never treat missing authorization configuration or evaluation errors as allow.
- Admin is the policy owner. Other services consume versioned/synchronized policy through common enforcement; they do not create divergent local policy rules.
- Use `common/authorization`, `common/interceptor`, and `common/middleware`. Do not implement per-service authorization shortcuts.
- Every new RPC or HTTP gateway route must include an action-to-resource mapping and positive/negative authorization tests. Include tests proving each mutation action is independent and that missing policy denies.

### Application behavior

- The public Next.js site, admin Vue app, vendor Vue app, and iOS app must only show or enable actions allowed by the permission information exposed through the authenticated application contract.
- UI permission checks are for UX only. Every operation must still be authorized by the owning backend service; hiding a button is never a security boundary.
- Each create, update, and delete control must check the corresponding exact action. Do not infer update/delete from create permission or role name alone.
- Handle `PermissionDenied`/HTTP 403 as a forbidden state, do not retry automatically, and do not show success-shaped fallbacks.
- Keep permission state scoped to the authenticated principal and refresh/invalidate it on login, logout, token refresh, role change, and policy change.

### MCP and tool permissions

- MCP authorization is distinct from application authorization. GitHub/MCP tool access does not grant a user permission to call a Talabat RPC or mutate domain data.
- MCP tools must use least privilege and the signed-in user's repository/resource access. Use read-only tools unless the user explicitly requests a write operation.
- For destructive or externally visible MCP writes (delete, merge, publish, permission changes), verify the target and require explicit user intent before acting.
- Never store MCP tokens or credentials in source, app settings, prompts, tool output, or logs.
- Apply this rule to every app and automation that invokes MCP. MCP is not a bypass around JWT, Casbin, service authorization, or repository policy.

## 11. GORM and database rules

Each service owns its database/schema.

Rules:

- Put GORM models in `internal/model`.
- Put database operations in `internal/repository`.
- Put business rules in `internal/service`.
- Put transport adapters in `internal/server`.
- Use soft deletes with `gorm.DeletedAt` where appropriate.
- Use transactions for multi-record atomic operations.
- Add indexes for high-frequency access and foreign-key fields.
- Use migrations in production.
- Use AutoMigrate only in development.
- Never expose GORM entities in RPC responses unless deliberately mapped.
- Never log SQL containing credentials or sensitive values.

Supported GORM targets:

- MySQL.
- PostgreSQL.
- SQLite.
- SQL Server.
- MongoDB where the selected implementation supports the required behavior.

Initialize databases through `common/db`, never duplicate driver setup inside services.

## 12. Configuration

Use Viper and service-owned `config.yaml`.

Each service must support:

- `env`.
- `grpc`.
- `database`.
- `redis`.
- `logger`.
- `jwt`.
- `storage`.
- `buffer`.

Environment variables must override YAML using `TALABAT_` and `AutomaticEnv`.

Never hardcode:

- Database DSNs.
- JWT secrets.
- CDN credentials.
- Broker endpoints.
- Public URLs.
- Ports intended for deployment.

Use `config.local.yaml` for local secret overrides. It is git-ignored.

## 13. Logging and observability

Use Zap through the common logger.

Every production log should carry, when available:

- service name;
- RPC method;
- trace ID;
- span ID;
- user ID;
- latency;
- outcome or error code.

Do not use `fmt.Println` or `log.Println` in production Go code.

Do not log:

- passwords;
- access or refresh tokens;
- authorization headers;
- payment secrets;
- cookie values;
- private keys;
- full DSNs.

Use sampling and rotation appropriate to production.

## 14. Events and buffering

Use `common/buffer` for event and message operations.

Mandatory buffer location:

```text
common/buffer/
├── buffer.go
├── events.go
├── redis_streams.go
├── kafka.go
├── rabbitmq.go
└── memory.go
```

Rules for adding an event:

- Add the event type and payload contract to `common/buffer/events.go`.
- Use a stable, namespaced event name.
- Carry an event ID, event type, source service, timestamp, trace ID, and payload.
- Publish only after the owning database transaction has committed.
- Consume through an idempotency key stored in the owning database or cache.
- On terminal failure, move to a bounded poison/dead-letter workflow.
- Never import Kafka, RabbitMQ, or Redis SDK types outside `common/buffer`.
- No service may define its own broker abstraction or publish directly through an SDK.

Supported driver abstractions:

- Redis Streams.
- Kafka.
- RabbitMQ.

Rules:

- Never import broker SDKs directly in services.
- Declare event types in `common/buffer/events.go`.
- Every event consumer must be idempotent.
- Consumers must handle retries, duplicate delivery, and poison messages.
- Events must carry IDs and timestamps.
- Publishing must not occur inside a repository unless the transaction boundary is explicitly designed.
- Cross-service side effects must tolerate partial failure.
- Use at-least-once delivery assumptions unless the implementation explicitly provides stronger guarantees.

## 15. Storage

The `upload` service is the single storage owner.

In development:

- `env == dev`
- `storage.driver == local`
- Files live under `services/{service}/upload/`
- Local delivery is only allowed for the development environment.

In production:

- `env == prod`
- Use Aliyun OSS, AWS S3, MinIO, Qiniu, or Tencent COS.
- Never serve production files from a local folder.
- Never upload development files to a production CDN without an explicit migration.
- Never expose provider secrets to clients or generated code.

Use `common/storage` and `common/upload`. Do not duplicate provider SDK setup in services.

## 16. Website integration

The public website uses Next.js and must call gRPC-web/generated clients through the edge gateway.

The admin and vendor websites use Vue 3.5.7 Composition API.

Website rules:

- No hand-written REST calls for business logic.
- No ad-hoc JSON RPC wrappers.
- Import generated protobuf clients.
- Keep public, admin, and vendor applications independent.
- Keep role/scope requirements explicit.
- Use Pinia for state that persists across components.
- Use Vue Router for route transitions.
- Use UnoCSS and Tailwind CSS v4 consistently.
- Do not introduce a new UI framework.
- Do not break existing routes or public APIs.
- Use loading, empty, error, forbidden, and retry states.
- Avoid storing refresh tokens in localStorage.

Generated TypeScript clients belong under service `api/v1/gen/ts` and are ignored from Git.

## 17. iOS integration

iOS consumes the same proto3 contracts.

Rules:

- Never hand-edit generated Swift.
- Never change an existing field number or type.
- Never rename an existing message or RPC.
- Generate Swift clients through the Makefile.
- Keep mobile generated code in `mobile/ios`.
- The mobile app must pass JWT metadata through the gRPC gateway.
- Preserve network and timeout behavior.

## 18. Common module rules

`common` contains only cross-cutting infrastructure.

Required areas:

- `global`
- `config`
- `logger`
- `middleware`
- `jwt`
- `buffer`
- `storage`
- `upload`
- `utils`
- `request`
- `response`
- `db`
- `cache`
- `captcha`
- `email`
- `sms`
- `errs`
- `interceptor`

No business logic may enter `common`.

No package in `common` may import a service package.

Services must reuse common implementations instead of copying helpers.

## 19. Security requirements

Every change must apply:

- Input validation.
- Least-privilege database credentials.
- Least-privilege cloud credentials.
- JWT verification.
- Casbin authorization for every protected operation.
- Independent `create`, `update`, and `delete` permissions; `read` permission for reads.
- Fail-closed authorization when policy mappings or enforcement dependencies are unavailable.
- Rate limiting at the gateway for untrusted endpoints.
- Parameterized GORM queries.
- Path traversal protection for uploads.
- MIME and size validation for uploads.
- No credential commits.
- No unsafe logging.
- No shell command injection.
- No unbounded pagination or file processing.
- Context deadlines.
- Bounded retries and exponential backoff.

Payment, auth, employee, CRM, accounting, and customer data require extra care. Encrypt or redact sensitive values as required by policy.

## 20. Failure handling

Every network operation must define:

- Timeout.
- Retry policy.
- Retryable versus terminal errors.
- Backoff.
- Deadline propagation.
- Idempotency key or equivalent.
- Partial-failure behavior.
- Observable metrics and logs.

Do not retry:

- Invalid argument errors.
- Authentication or authorization failures.
- Permanent not-found or conflict responses.
- Non-idempotent mutations unless an idempotency key is available.

Use gRPC codes consistently:

- `InvalidArgument`.
- `Unauthenticated`.
- `PermissionDenied`.
- `NotFound`.
- `AlreadyExists`.
- `Aborted`.
- `Unimplemented`.
- `Internal`.
- `Unavailable`.
- `DeadlineExceeded`.
- `ResourceExhausted`.

## 21. Implementation workflow

For every code change:

1. Inspect the relevant files and tests.
2. Identify the minimum complete implementation surface.
3. Add or modify code surgically.
4. Add focused tests for behavior introduced or changed.
5. Format changed code.
6. Run the smallest relevant test/build command.
7. Expand validation only if focused tests pass.
8. Review the final diff.
9. Report all remaining risks or unavailable validation.

Do not leave unrelated files modified.

Do not revert user changes.

Do not hide failures or claim tests passed when they did not run.

## 22. Testing rules

Use Go test files alongside or below the owning package.

Tests must cover:

- Happy path.
- Validation failures.
- Not-found behavior.
- Authentication and authorization boundaries.
- Per-action authorization for create/update/delete and read access.
- Pagination.
- Soft-delete behavior.
- Idempotency where events or mutations are involved.
- Partial failures and retries where applicable.
- Proto compatibility for contract changes.

Do not add tests that merely restate constants or framework behavior.

Prefer integration tests for repository transactions and gRPC transport behavior.

Prefer table tests for pure validation and mapping.

## 23. Generated artifacts

Never commit:

- `.pb.go` from `api/v1/gen/go`.
- TypeScript output from `api/v1/gen/ts`.
- Swift output from `api/v1/gen/swift` or `mobile/ios`.
- Secrets.
- Uploaded files.
- Local databases.
- Logs.

The exception is generated public protobuf output under `proto/**/*.pb.go` only if the repository explicitly decides to commit shared contract output.

Regenerate artifacts with Make targets rather than manual edits.

## 24. Git and pull request rules

Create small, reviewable changes.

Before finalizing:

- Inspect `git diff --stat`.
- Inspect `git diff`.
- Check no generated or secret files were accidentally added.
- Verify the affected Go modules compile.
- Verify proto compatibility.
- Update documentation directly related to behavior.
- Include validation commands and results in the final response.

Do not amend commits unless explicitly requested.

Do not reset or discard user work.

Do not create commits unless the user explicitly requests them.

## 25. Response requirements

Every implementation response should:

1. Start with a short "Understanding" line.
2. State the plan in at most five bullets.
3. Name affected files with full workspace paths.
4. Implement or explain the result concisely.
5. End with "Compliance check".
6. Explicitly call out any website or iOS impact.
7. Report tests actually run and any failures.

## 26. Forbidden shortcuts

The following are forbidden:

- HTTP/REST between services.
- Direct database access across service boundaries.
- REST business APIs added for convenience.
- Breaking protobuf field contracts.
- Hand-writing generated clients.
- Copying code instead of extracting it into `common`.
- Skipping `go.work` updates for a new service.
- Skipping JWT and interceptors for a new service.
- Hardcoding secrets or provider credentials.
- Serving local development files in production.
- Serving CDN files for development storage.
- Using Tailwind v3 or older.
- Using Vue Options API.
- Using `fmt.Println` or `log.Println` in production code.
- Hiding build or test failures.
- Making broad speculative changes.
- Claiming validation when validation did not run.

## 27. Completion criteria

A task is complete only when:

- The implementation is persistent.
- Affected code compiles.
- Focused tests pass.
- Proto contracts remain compatible or an approved v2 migration exists.
- `go.work` is valid.
- Generated artifacts are not manually modified.
- No secrets or unrelated files are introduced.
- Documentation and Make targets reflect any build changes.
- The final result is concise and explicit.
