# Public Proto Contracts

Public contracts owned by each domain live in `services/{name}/api/v1/{name}.proto`.
Cross-domain contracts that are intentionally shared may live in `proto/v1`.

All contracts use `proto3` and must follow the package convention:

```text
talabat.{domain}.v1
```

Never reuse or change field numbers. Reserve removed field numbers and names.
Generated Go, TypeScript, and Swift code is excluded from source control and
may be reproduced with `make proto`.
