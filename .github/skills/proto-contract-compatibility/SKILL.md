---
name: proto-contract-compatibility
description: Use whenever adding or changing proto3 services, messages, fields, RPC methods, generated clients, or grpc-web/mobile bindings.
---

# Proto Contract Compatibility Skill

## Inspect

Read all existing occurrences of affected package names, messages, RPC names, and field numbers.

Search:

- service proto files;
- server implementations;
- generated call sites;
- Makefile generation;
- web imports;
- iOS imports;
- tests.

## Safe changes

- Add a new RPC.
- Add a field with a number that has never been used.
- Add a new message.
- Add a new service.
- Add a new enum value using a compatible value number.
- Extend a repeated or optional field set only when wire semantics remain safe.

## Forbidden changes

- Rename or remove a field without reservation.
- Reuse a field number.
- Change scalar or message field type.
- Change a field from singular to repeated, or vice versa.
- Remove or rename an RPC.
- Rename a package used by web or iOS clients.
- Change Go package name unexpectedly.
- Change generated client code manually.

## Removed fields

For each removed field:

```proto
reserved 5;
reserved "old_field_name";
```

Never reserve a number that is still in use.

## Breaking contract

If the change is truly breaking:

1. Stop and warn the user.
2. Propose a `talabat.{domain}.v2` package.
3. Keep v1 available during migration.
4. Define migration behavior.
5. Define web and iOS rollout order.
6. Add compatibility tests.

## Validation

Run:

```bash
make proto-check
make proto-go
make proto-ts
make proto-swift
```

For TypeScript or Swift generators that are unavailable locally, do not claim they ran. Record the missing generator and preserve the Makefile command.
