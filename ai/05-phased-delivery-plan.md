# Phased Delivery Plan

## Phase 0: Project Baseline

- Normalize repo structure to `frontend/` and `backend/`
- Replace legacy compose/task templates with marketplace-focused versions
- Add `.env.example`
- Ensure `task launch`, `task launch dev`, `task test` work end-to-end

Exit criteria:

- Fresh machine can run project with only Docker + Task installed

## Phase 1: Core Marketplace APIs + UI

- Auth (register/login/me)
- Course catalog and course detail
- Instructor creates draft course, sections, lectures
- Basic learner enrollment flow (manual or free course)

Exit criteria:

- Student can register, browse, enroll, and open learning player

## Phase 2: Adapterized Payment and Video (Mock)

- Implement `PaymentProvider` mock adapter
- Implement `VideoProvider` mock adapter
- Wire frontend checkout and lecture upload/player to adapter responses

Exit criteria:

- End-to-end flows run without real providers
- Provider swap points are stable and tested

## Phase 3: Production Providers

- Payment provider (e.g., Stripe Connect) implementation
- Video provider (e.g., Mux/Cloudflare Stream/AWS media stack) implementation
- Webhooks, retries, idempotency handling

Exit criteria:

- Real purchase and playback work in staging
- Operational runbooks are documented

## Phase 4: Hardening and Scale

- Rate limiting and abuse controls
- Search indexing improvement
- Queue-backed async jobs for heavy tasks
- Caching and query optimization
- Monitoring, alerting, dashboards

Exit criteria:

- Meets traffic and reliability targets

## Risks and Mitigations

1. Risk: legacy infrastructure files are not aligned with target product.
   Mitigation: replace them in Phase 0 before feature work.

2. Risk: provider integration can block delivery.
   Mitigation: enforce adapter-first implementation and mock providers.

3. Risk: frontend/backend contracts drift.
   Mitigation: typed API contracts and API smoke tests in CI.

## Definition of Done (MVP)

- User can browse, purchase (or simulate purchase), enroll, and watch lessons
- Instructor can create and publish a course draft
- All workflows run via Docker and Task commands
- Tests pass through `task test`

