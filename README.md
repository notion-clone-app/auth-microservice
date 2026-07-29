# Notion Clone — Authentication Service

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![gRPC](https://img.shields.io/badge/API-gRPC-244c5a?logo=google&logoColor=white)](https://grpc.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Project status](https://img.shields.io/badge/status-active_development-orange)](#project-status)

An authentication and session-management microservice for an open-source,
Notion-inspired collaboration platform.

This repository is more than a standalone authentication example. It is part of
a long-running engineering project that explores how a familiar SaaS product
can be decomposed into understandable, independently evolving services.

> [!IMPORTANT]
> This is an independent educational project. It is not affiliated with,
> endorsed by, or connected to Notion Labs, Inc. “Notion” is used only to
> describe the product category and inspiration.

## Contents

- [Why this repository exists](#why-this-repository-exists)
- [Role in the wider platform](#role-in-the-wider-platform)
- [Current capabilities](#current-capabilities)
- [Authentication model](#authentication-model)
- [Architecture](#architecture)
- [Run locally with Docker](#run-locally-with-docker)
- [API surface](#api-surface)
- [Database migrations](#database-migrations)
- [Project status](#project-status)
- [Roadmap](#roadmap)
- [Contributing](#contributing)

## Why this repository exists

The project has three complementary goals.

### Build a real service, not a tutorial snippet

Authentication examples often stop after generating a JWT. Real systems also
need password storage, persistent sessions, refresh-token rotation, revocation,
database migrations, safe error contracts, configuration, and operational
boundaries.

This repository develops those concerns as one coherent service.

### Explore backend architecture in public

The codebase is an evolving study of:

- domain-driven boundaries in a Go application;
- the separation between transport, application, domain, and infrastructure;
- gRPC contracts behind an HTTP API gateway;
- stateful sessions combined with short-lived JWT access tokens;
- transactional consistency and idempotent database migrations;
- security decisions and the trade-offs behind them.

The intention is not to present every decision as universally correct. The
repository documents a system as it grows, including the constraints,
refactorings, and lessons discovered along the way.

### Create a long-term engineering narrative

The wider Notion Clone project is also a foundation for a long-running LinkedIn
series. Each meaningful stage can become a focused engineering story:

- why a service boundary was introduced;
- how an authentication bug was diagnosed;
- why passwords moved from plain text to Argon2id;
- how refresh-token rotation changes the threat model;
- where validation belongs in a DDD-oriented application;
- why schema migrations run before the service starts;
- when a gateway should validate a token locally or call the SSO service.

The repository provides the working code and historical context behind that
content, rather than serving as a polished demo created after the fact.

## Role in the wider platform

The Authentication Service owns user credentials, authentication sessions, and
token lifecycle. It does not own documents, workspaces, pages, permissions, or
collaboration data.

```mermaid
flowchart LR
    Client["Web or mobile client"]
    Gateway["API Gateway<br/>HTTP/JSON, cookies, auth middleware"]
    SSO["Authentication Service<br/>gRPC"]
    DB[("PostgreSQL<br/>users and sessions")]
    Services["Other platform services<br/>documents, workspaces, collaboration"]

    Client -->|HTTP/JSON| Gateway
    Gateway -->|gRPC| SSO
    SSO --> DB
    Gateway -->|authenticated requests| Services
```

The API Gateway is the public edge of the platform. It translates HTTP/JSON
requests into gRPC calls, manages browser-facing authentication cookies, and
passes verified identity metadata to internal services.

This service is the source of truth for:

- registration and credential verification;
- password hashes;
- login sessions;
- access and refresh token issuance;
- refresh-token rotation;
- session revocation during logout;
- retrieval of the currently authenticated user.

Shared protobuf definitions live in the separate
[`notion-clone-app/protos`](https://github.com/notion-clone-app/protos)
repository so the gateway and backend services compile against the same
contract.

## Current capabilities

| Capability | Status | Notes |
| --- | --- | --- |
| User registration | Implemented | User and initial session are saved atomically |
| Password hashing | Implemented | Argon2id with a unique cryptographic salt |
| Login | Implemented | Returns access and refresh tokens |
| Access tokens | Implemented | Short-lived HS256 JWT containing user and session IDs |
| Refresh tokens | Implemented | Persistent session-backed JWT |
| Token rotation | Implemented | A refresh replaces the previous session ID atomically |
| Current user (`Me`) | Implemented | Returns the authenticated user |
| Logout | Implemented | Revokes the persisted session |
| Structured API errors | Implemented | Uses standard gRPC status details |
| Database migrations | Implemented | Required and explicitly invoked optional sets |
| Local Docker environment | Implemented | SSO, migrator, and PostgreSQL |
| Password recovery | Planned | Single-use, expiring recovery tokens |
| Email verification | Planned | Requires a notification provider |
| MFA and passkeys | Planned | Intended as later authentication methods |

## Authentication model

The service uses short-lived access tokens and stateful refresh sessions.

```mermaid
sequenceDiagram
    participant Client
    participant Gateway
    participant SSO
    participant DB as PostgreSQL

    Client->>Gateway: Login credentials
    Gateway->>SSO: Login (gRPC)
    SSO->>DB: Load user and verify password hash
    SSO->>DB: Create refresh session
    SSO-->>Gateway: Access token + refresh token
    Gateway-->>Client: Auth response / secure cookies

    Client->>Gateway: Refresh request
    Gateway->>SSO: Refresh token
    SSO->>DB: Atomically rotate session
    SSO-->>Gateway: New token pair
```

- Access tokens are short-lived and can be validated by the gateway without a
  database round trip.
- Refresh tokens are checked against persistent session state.
- Refreshing rotates the session identifier, preventing reuse of the previous
  refresh token.
- Logging out deletes the session and makes future refresh attempts fail.

The current implementation uses a shared HMAC secret for local development.
Moving to asymmetric signing with public-key distribution is part of the
production-hardening roadmap.

## Architecture

The repository follows a pragmatic DDD-inspired structure:

```text
.
├── cmd/
│   ├── sso/                  # Authentication service entry point
│   └── migrator/             # Database migration entry point
├── config/                   # Local and container configuration
├── internal/
│   ├── app/                  # Dependency composition and gRPC lifecycle
│   ├── domain/
│   │   ├── session/          # Session entity and invariants
│   │   └── user/             # User entity and email/password rules
│   ├── infra/
│   │   ├── database/         # PostgreSQL connection
│   │   ├── jwt/              # Token signing and verification
│   │   ├── migration/        # Embedded transactional migrations
│   │   ├── password/         # Argon2id implementation
│   │   ├── repository/       # PostgreSQL adapters
│   │   └── uuid/             # Identifier generation
│   ├── transport/
│   │   └── grpc_transport/   # Protobuf mapping and public error contracts
│   └── use-case/
│       ├── authentication/   # Refresh, current user, and logout
│       ├── login/            # Credential authentication
│       └── registration/     # User and initial-session creation
├── compose.yaml
└── Dockerfile
```

The dependency direction is intentional:

```text
transport → use cases → domain
                    ↘ repository interfaces

infrastructure → implements application ports
app            → composes the concrete dependencies
```

Transport DTO validation remains at the gRPC boundary. Business invariants live
in domain constructors and value objects. Use cases coordinate the workflow,
while repositories translate between domain entities and PostgreSQL models.

## Technology

- **Go 1.25**
- **gRPC and Protocol Buffers**
- **PostgreSQL 17**
- **sqlx and lib/pq**
- **Argon2id** for password hashing
- **JWT** access and refresh tokens
- **Docker Compose** for the local environment
- **Embedded SQL migrations** with checksums and PostgreSQL advisory locking

## Run locally with Docker

Prerequisites:

- Docker with the Compose plugin;
- ports `8088` and `5432` available.

Start the complete local stack:

```bash
docker compose up --build
```

Compose starts the components in dependency order:

```text
PostgreSQL healthy
        ↓
required migrations completed
        ↓
SSO gRPC service started
```

Local endpoints and credentials:

| Resource | Value |
| --- | --- |
| SSO gRPC address | `localhost:8088` |
| PostgreSQL address | `localhost:5432` |
| Database | `notion_clone_sso` |
| User | `postgres` |
| Password | `password` |

These credentials and the JWT secret in `config/docker.yaml` are intended only
for local development.

Stop the stack:

```bash
docker compose down
```

Remove the stack together with local database data:

```bash
docker compose down -v
```

## Run without Docker

Start a compatible PostgreSQL instance, then run:

```bash
go run ./cmd/migrator --config=config/local.yaml -set required
go run ./cmd/sso --config=config/local.yaml
```

The configuration path can also be supplied through `CONFIG_PATH`.

For deployed environments, provide a strong secret through `JWT_SECRET`. Never
reuse the local development value.

## API surface

The service exposes gRPC methods that are mapped to HTTP by the API Gateway:

| gRPC method | HTTP route | Authentication |
| --- | --- | --- |
| `Auth.Register` | `POST /v1/auth/register` | Public |
| `Auth.Login` | `POST /v1/auth/login` | Public |
| `Auth.Refresh` | `POST /v1/auth/refresh` | Refresh token |
| `Auth.Me` | `GET /v1/auth/me` | Access token |
| `Auth.Logout` | `POST /v1/auth/logout` | Access token |

The canonical request and response definitions belong to the shared protobuf
repository. This repository implements that contract; it does not duplicate it.

## Database migrations

Required schema migrations run automatically before SSO starts in Docker
Compose. They create the tables and constraints needed by the current service
version.

Run required migrations manually:

```bash
go run ./cmd/migrator --config=config/local.yaml -set required
```

Optional migrations are deliberately excluded from service startup. They are
intended for non-critical indexes, backfills, or operational changes that may
need their own maintenance window:

```bash
go run ./cmd/migrator --config=config/local.yaml -set optional
```

Applied migrations are recorded with a checksum. Editing an already-applied
migration is treated as an error; changes should be introduced as a new version.

## Error contract

Expected client errors use standard gRPC status codes and structured details:

- `google.rpc.BadRequest` describes field-level validation failures;
- `google.rpc.ErrorInfo` exposes stable machine-readable reasons;
- internal database and cryptographic errors are logged by the service and are
  not leaked to clients.

Clients should branch on status codes and stable `reason` values rather than
matching human-readable messages.

## Development

Run the test suite:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

Format the code:

```bash
go fmt ./...
```

Before proposing a change, make sure tests and static analysis pass.

## Project status

The project is under active development. The current implementation is suitable
for local development, architectural experiments, and educational discussion.
It has not yet completed a production security review.

Known production-hardening areas include:

- asymmetric access-token signing and JWKS distribution;
- password recovery and verified email ownership;
- authentication rate limiting and abuse prevention;
- refresh-token reuse detection and security event auditing;
- secret management outside configuration files;
- distributed tracing, metrics, and security-focused logs;
- integration tests against PostgreSQL;
- key rotation and migration of active sessions;
- MFA, WebAuthn, and passkey support.

## Roadmap

The roadmap intentionally follows the evolution of a real product rather than a
fixed tutorial checklist:

1. Stabilize registration, login, refresh, logout, and gateway integration.
2. Add password recovery with single-use, expiring tokens.
3. Add email verification and notification delivery.
4. Introduce rate limiting and authentication security events.
5. Move access-token verification to asymmetric keys and JWKS.
6. Add integration and end-to-end authentication tests.
7. Explore MFA, WebAuthn, and passkeys.
8. Document operational deployment, observability, and incident scenarios.

## Contributing

Issues, architectural discussions, documentation improvements, and focused pull
requests are welcome.

Useful contributions include:

- a reproducible bug report;
- a security concern with a clear threat scenario;
- additional tests around existing behavior;
- improvements that preserve layer boundaries;
- documentation explaining a trade-off, not only the final implementation.

For larger changes, open an issue first and describe:

1. the problem being solved;
2. the affected boundary or use case;
3. the proposed behavior;
4. security and compatibility implications;
5. how the change will be tested.

## Related repositories

- [Shared protobuf contracts](https://github.com/notion-clone-app/protos)
- [API Gateway](https://github.com/notion-clone-app/api-gateway)

More services will be linked here as the wider platform becomes public.

---

Built in public as a long-term exploration of Go, authentication, distributed
systems, and the engineering decisions behind a Notion-inspired platform.
