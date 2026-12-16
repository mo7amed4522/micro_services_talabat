---
name: frontend-proto-client
description: Use for Next.js public website, Vue admin/vendor website, or generated TypeScript gRPC-web integration.
---

# Frontend Proto Client Skill

## Platform selection

Public:

- Next.js App Router.
- Tailwind CSS v4.

Admin and vendor:

- Vue 3.5.7.
- Composition API.
- Vite 6.2.3.
- Pinia.
- Element Plus.
- UnoCSS.
- Vue Router.
- ECharts.
- VueUse.
- Tailwind CSS v4.

## Integration rules

- Import generated clients from service API output.
- Route access through a grpc-web/HTTP2 gateway.
- Never replace business RPC calls with ad-hoc REST.
- Preserve route names and existing UI contracts unless explicitly changed.
- Keep public, admin, and vendor apps separate.
- Respect JWT role and scope boundaries.
- Check the exact `create`, `update`, or `delete` permission before exposing/enabling that action; read access requires `read`.
- Keep permission state scoped to the authenticated principal and invalidate it after login/logout, token refresh, role changes, or policy updates.
- Treat UI checks as usability only: the owning backend must enforce Casbin on every operation.
- Handle permission-denied responses explicitly; do not retry or display success-shaped fallbacks.
- Do not store refresh tokens in localStorage.
- Define loading, empty, error, forbidden, and retry states.

## Compatibility

When a proto field or RPC changes:

1. Verify its wire compatibility.
2. Regenerate TypeScript.
3. Update only call sites affected by the contract.
4. Compile the owning web application.
5. Verify no REST fallback was introduced.
6. Verify action-specific permission behavior for the public Next.js, admin Vue, or vendor Vue app being changed.
