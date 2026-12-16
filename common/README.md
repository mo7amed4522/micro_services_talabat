# Talabat Common Module

This module provides cross-cutting infrastructure for the Talabat microservices.
It follows the organization and utility-style conventions of gin-vue-admin while
adapting transport, security, and infrastructure to gRPC and microservices.

## Packages

- `global` - shared runtime resources
- `config` - Viper configuration models and loader
- `logger` - Zap logger
- `middleware` - Gin JWT and Casbin middleware
- `jwt` - JWT signing and verification
- `buffer` - Redis Streams, Kafka, RabbitMQ, and memory event broker
- `storage` - local and CDN storage boundary
- `upload` - upload validation and storage helpers
- `utils` - shared safe utilities
- `request` - bounded pagination models
- `response` - common gRPC response helpers
- `db` - GORM database initialization
- `cache` - Redis operations
- `captcha` - provider-neutral captcha store
- `email` - provider-neutral email sender
- `sms` - provider-neutral SMS sender
- `errs` - typed domain error mapping
- `interceptor` - gRPC interceptors
- `authorization` - common role/resource/action mapping (`create`, `read`, `update`, `delete`)

## Invariants

- Do not import service packages from this module.
- Do not place business logic in `common`.
- Use broker SDKs only in `common/buffer`.
- Use storage provider SDKs only in `common/storage` or the upload service.
- Use typed errors and gRPC status codes at transport boundaries.
- Authorize every protected operation. Mutation actions are independent and unknown mappings deny by default.
- Never log or persist raw secrets, JWTs, cookies, or DSNs.
