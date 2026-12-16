---
name: mobile-proto-client
description: Use for iOS Swift contract generation and mobile use of Talabat protobuf and gRPC clients.
---

# Mobile Proto Client Skill

## Rules

- iOS uses generated Swift protobuf and gRPC clients.
- Generated code is never edited manually.
- Existing field numbers and types are immutable.
- Existing RPC names remain stable.
- Mobile authentication metadata passes JWT through the grpc-web or HTTP/2 gateway.
- Each create, update, and delete UI action checks its own permission; read access requires `read`.
- UI checks are not a security boundary; the owning service enforces JWT and Casbin for every RPC.
- Handle `PermissionDenied` explicitly and never retry it as a transient error.
- Network deadlines and reconnection behavior remain explicit.

## Workflow

1. Validate the proto contract.
2. Regenerate Swift clients through `make proto-swift`.
3. Update the owning Swift call site only.
4. Preserve old RPC and field compatibility.
5. Report unavailable Swift build tooling honestly.
