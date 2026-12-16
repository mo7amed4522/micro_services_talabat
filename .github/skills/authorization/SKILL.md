---
name: authorization
description: Use for any authentication, authorization, Casbin policy, permission, role, scope, protected RPC, application action, or access-control change.
---

# Authorization Skill

Read `AGENTS.md` and `.github/copilot-instructions.md` first. This skill applies to all Talabat backend services, public/admin/vendor web apps, iOS, and automations.

## Permission contract

Use the permission tuple:

```text
principal role + owning domain resource + exact action
```

Actions are independent:

- `create`
- `read`
- `update`
- `delete`

Permission to perform one action never implies another. A signed-in principal without an applicable permission is denied.

## Backend is authoritative

- Verify JWT signature and issuer before reading claims.
- Obtain subject, role, and scope only from verified claims or trusted service identity.
- Authorize every protected operation before business logic or repository calls.
- Every create/update/delete RPC or gateway operation must check its own exact action.
- Read RPCs must check `read`.
- Map known RPC methods with `common/authorization`; give non-CRUD methods an explicit mapping.
- Use the default Casbin model from `common/authorization.DefaultModel()` unless an approved model extension is required.
- Never add a mutation RPC to an unauthenticated/public method allowlist.
- Verify object ownership, tenant, and resource-level constraints in the owning service.
- Admin owns policy changes. Other services consume policy using common enforcement.
- If authn/authz, policy, or mapping is unavailable or errors, fail closed.
- Public method exceptions must use an exact allowlist with a documented reason. Never allow mutation methods through public exceptions.

## Frontend and iOS

- Public Next.js, admin Vue, vendor Vue, and iOS may hide or disable controls using authenticated permission data.
- Frontend checks improve UX only; never rely on them for security.
- Keep each action separately checked; do not infer abilities from a role label.
- Handle gRPC `PermissionDenied` or HTTP 403 as forbidden. Do not retry it as transient or report success.
- Clear or refresh cached permissions on login, logout, token refresh, role change, and policy change.

## MCP and automation

- MCP credentials grant access only to tools/resources explicitly authorized for the signed-in user. They do not grant any Talabat application permission.
- Never let an MCP tool call bypass application JWT, Casbin, tenant, or ownership checks.
- Use read-only MCP tools by default. Perform writes only when directly requested and within the named resource scope.
- Confirm target and intent before destructive or externally visible writes such as delete, merge, publish, or permission changes.
- Keep credentials out of tracked files, logs, prompts, and output.

## Required tests

Add positive and negative authorization tests proving:

1. A permitted action succeeds.
2. The same principal without that action is denied.
3. `create` does not grant `update` or `delete`.
4. Unknown methods fail closed.
5. Missing enforcer or policy evaluation failure never calls business logic.
6. Object ownership and tenant boundaries are enforced where relevant.
