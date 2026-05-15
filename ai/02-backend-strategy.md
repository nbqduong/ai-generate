# Backend Strategy (Go)

## Goal

Deliver a clean Go backend that supports marketplace core flows now, while exposing extension points for video and payments later.

## API Scope (MVP)

- `POST /auth/register`
- `POST /auth/login`
- `GET /courses`
- `GET /courses/:slug`
- `POST /instructor/courses`
- `POST /instructor/courses/:id/sections`
- `POST /instructor/courses/:id/lectures`
- `POST /checkout/session` (through payment adapter)
- `POST /webhooks/payment` (adapter entrypoint)
- `POST /courses/:id/enroll` (internal/manual for placeholder mode)
- `GET /me/enrollments`
- `GET /me/progress/:courseId`
- `POST /me/progress/:lectureId`

## Package Boundaries

Use explicit package ownership:

- `internal/domain/course`: entities + service for course publishing
- `internal/domain/enrollment`: order->enrollment workflow
- `internal/domain/payment`: payment orchestration through port
- `internal/domain/video`: upload/playback orchestration through port
- `internal/store`: Postgres repositories
- `internal/provider/payment`: adapters (mock first)
- `internal/provider/video`: adapters (mock first)

## Adapter Contracts

```go
package payment

type Provider interface {
    CreateCheckoutSession(ctx context.Context, req CreateCheckoutSessionRequest) (CreateCheckoutSessionResponse, error)
    ParseWebhook(ctx context.Context, headers map[string]string, payload []byte) (WebhookEvent, error)
}
```

```go
package video

type Provider interface {
    CreateUploadTarget(ctx context.Context, req CreateUploadTargetRequest) (CreateUploadTargetResponse, error)
    GetPlayback(ctx context.Context, assetID string) (PlaybackInfo, error)
}
```

## Placeholder Implementations (Now)

### Mock payment adapter

- Generates fake checkout id and URL
- Persists payment intent row with `status = pending`
- Provides a local endpoint to mark success/failure for testing

### Mock video adapter

- Generates fake upload target and playback URL
- Stores adapter metadata in lecture asset table
- Simulates processing states (`uploaded`, `ready`)

## Data Model (MVP)

Core tables:

- `users`
- `instructor_profiles`
- `courses`
- `course_sections`
- `lectures`
- `lecture_assets`
- `orders`
- `order_items`
- `enrollments`
- `lecture_progress`
- `reviews`

Infra tables:

- `idempotency_keys`
- `outbox_events` (optional in phase 2+)

## Security and Access Rules

- JWT-based auth for API
- Role model: `student`, `instructor`, `admin`
- Course content access only for enrolled users or owner instructor
- Instructor routes protected by instructor role

## Testing Strategy

- Unit tests for domain services
- Repository integration tests against ephemeral Postgres
- Contract tests for adapters (mock provider behavior)
- API smoke tests for auth/course/checkout/enrollment critical path

## Pros

- Keeps business logic independent from provider lock-in
- Easy migration from mock provider to real provider
- Scales operationally before microservice split is needed

## Cons

- Extra interfaces/abstractions add code volume initially
- Requires strict ownership of domain packages to avoid coupling

