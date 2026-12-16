# Talabat Microservices — Build Plan

This plan follows `AGENTS.md` and `.github/copilot-instructions.md`.

Current state:

- `common/` is built (35 Go files, includes tests).
- 15 service folders exist with `go.mod` and `config.yaml`.
- Only `services/auth/api/v1/auth.proto` exists. The other 14 services have no proto files.
- `proto/v1/` has no contracts yet.
- `web/` is empty.
- `mobile/` is empty.

## Phase 0 — Check the baseline

- Run `go work sync`.
- Run `make common-test`.
- Run `make proto-check`.
- Check that `protoc` and the Go, TS, and Swift plugins exist.
- Report what is missing. Do not claim a generator ran if it is not installed.

## Phase 1 — Contracts for all 15 services

- Add `services/{name}/api/v1/{name}.proto` for the 14 services that have none.
- Rules for each proto: `proto3`, package `talabat.{domain}.v1`, Go package option, CRUD, paginated `List`, `GetByID`, and action methods for non-CRUD work.
- Add shared contracts in `proto/v1` only when more than one service needs them.
- Generate with `make proto-go`, `make proto-ts`, `make proto-swift`.
- Run `make proto-check`.
- Never edit generated output by hand. Never reuse or change field numbers.

## Phase 2 — Auth service (`services/auth`)

Build auth first because every service validates its tokens.

- Wiring: `config.yaml`, `logger`, `common/db`, gRPC server with all interceptors, health, graceful shutdown.
- Layout: `internal/server`, `internal/service`, `internal/repository`, `internal/model`.
- RPCs: register, login, refresh, validate, logout.
- JWT claims: `sub`, `role`, `scope`, `iss`, `exp`, `iat`, `jti`.
- Short-lived access tokens, hashed passwords, explicit refresh token handling.
- Tests: bad signature, wrong issuer, expired token, raw password never stored.
- Check: `go build ./services/auth/...`, `go test ./services/auth/...`.

## Phase 3 — Admin service (`services/admin`)

Build admin second because it owns Casbin policy.

- Administrators, roles, permissions, and policy CRUD.
- Policy mappings for every domain resource and action: `create`, `read`, `update`, `delete`.
- Tests: create does not grant update or delete, unknown method denies, missing policy denies.
- Check: `go build ./services/admin/...`, `go test ./services/admin/...`.

## Phase 4 — Domain services

Order: `customer`, `vendor`, `employee`, `department`, `hr`, `crm`, `content`, `product`, `inventory`, `payment`, `accountant`, `analysis`, `upload`.

- Use the same structure as auth. Each service owns its own config, model, repository, service, server, and gRPC wiring.
- `upload` is the only storage owner. It uses `common/storage` and `common/upload`. Dev uses local storage. Prod uses a CDN provider.
- Each service: exact-method public allowlist only where needed, Casbin on every protected RPC, object ownership and tenant checks in the service layer, typed errors through `common/errs`.
- After auth, admin, and one reference service are done, the rest can be built in parallel because each owns its schema.
- Check per service: `go build ./services/{name}/...`, `go test ./services/{name}/...`.

## Phase 5 — Events

- Add event types and payloads to `common/buffer/events.go`.
- Publish only after the owning database commit, through `common/buffer.Broker`.
- Consumers are idempotent (idempotency key in the owning database), retry, and use a bounded poison/dead-letter path.
- First links: payment to accountant, upload to content, product and inventory updates.
- Tests: duplicate delivery and partial failure.

## Phase 6 — Edge gateway

- Expose gRPC-web and HTTP2 for the web apps and iOS.
- Add JWT validation and `common/middleware` Casbin on allowed HTTP routes.
- Add rate limiting on untrusted endpoints, health, and graceful shutdown.
- The gateway holds no business logic.

## Phase 7 — Web apps (`web/`)

Three separate apps:

- Public site: Next.js App Router, Tailwind CSS v4.
- Admin site: Vue 3.5.7 Composition API, Pinia 2.2.2, Element Plus 2.10.2, UnoCSS 66.4.2, Vue Router 4.4.3, ECharts 5.5.1, VueUse, Tailwind CSS v4.
- Vendor site: same Vue stack as admin.

Rules:

- Use generated TypeScript clients from `api/v1/gen/ts` through the gateway. No REST business calls.
- Send JWT metadata on calls. Load permission data from the backend.
- Clear or refresh permission state on login, logout, token refresh, role change, and policy change.
- Each create, update, and delete control checks its own exact permission. Read needs `read`.
- `PermissionDenied` and HTTP 403 show a forbidden state. No retry. No success fallback.
- Do not store refresh tokens in `localStorage`.
- Every screen has loading, empty, error, forbidden, and retry states.
- Check each app: build or typecheck, start the dev server, show the preview.

## Phase 8 — iOS

- Run `make proto-swift` to generate Swift clients under `mobile/ios`.
- Never edit generated Swift by hand.
- Pass JWT metadata through the gateway.
- Check each action permission separately. Handle `PermissionDenied` explicitly.
- Report missing Swift build tools honestly.

## Phase 9 — Hardening and finish

- Add `config.prod.yaml` for each service. Secrets come from environment variables only.
- Logs carry service name, RPC method, trace ID, user ID, latency, and outcome. No secrets.
- Add missing focused tests: pagination, soft delete, auth boundaries, transactions.
- Update `README.md` and `Makefile` when build steps change.
- Final checks: `go work sync`, `make proto-check`, build and test all services, `make common-test`.

## Start order

1. Phase 0.
2. Phase 1, with `auth.proto` reviewed first.
3. Phase 2, then Phase 3.
4. Phase 4 in small batches.
5. Phases 5 to 9.
