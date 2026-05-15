# Target Architecture

## Objective

Build an e-learning marketplace similar to Udemy with:

- Nuxt.js frontend
- Go backend
- PostgreSQL for core relational data
- Redis for cache, session-like ephemeral state, and background coordination
- Dockerized build and runtime
- Deferred video and payment implementation behind adapter interfaces

## Recommended Stack

### Frontend

- Framework: Nuxt 3
- Language: TypeScript
- UI: Vue 3 + Nuxt app router
- Styling: Tailwind CSS
- State: Pinia
- Data access: `useFetch` / server routes / typed API client

### Backend

- Language: Go 1.23+
- HTTP framework: Fiber or Chi
- Recommendation: `Chi`
  - Closer to idiomatic Go
  - Easier to keep architecture explicit
  - Lower abstraction cost
- API style: REST first
- Background jobs: lightweight worker process in the same repo
- Migrations: `golang-migrate`
- SQL access: `sqlc` or `pgx`
- Recommendation: `pgx` first, `sqlc` if query volume grows

### Database

- PostgreSQL 16
- Redis 7

### Infrastructure

- Docker Compose for local orchestration
- Taskfile for one-command workflows
- Nginx optional locally; not required for first working version

## High-Level System Design

### Frontend responsibilities

- Public catalog pages
- Course detail pages
- Authentication flows
- Instructor dashboard
- Student dashboard
- Checkout initiation
- Course player shell

### Backend responsibilities

- Auth and user management
- Course, section, lecture, category, enrollment, order, review APIs
- Admin and instructor APIs
- Access control
- Deferred provider orchestration for video and payments

### Provider adapters

Implement interfaces now with placeholder providers:

- `VideoProvider`
- `PaymentProvider`

Initial placeholder implementations can:

- return mock upload/playback URLs
- simulate checkout sessions
- store simple text status in database

This lets the product be built before selecting Mux/Cloudflare Stream/Stripe later.

## Core Domains

- Users
- Instructor profiles
- Courses
- Course sections
- Lectures
- Assets
- Orders
- Enrollments
- Reviews
- Progress tracking
- Categories and search metadata

## Architectural Principles

- Monorepo layout with clear separation of frontend/backend/infrastructure
- Domain-first backend packages
- Avoid premature microservices
- Use ports/adapters for external systems
- Keep first release operationally simple

## Target Repository Shape

```text
/backend
  /cmd
    /api
    /worker
  /internal
    /config
    /http
    /middleware
    /domain
      /user
      /course
      /catalog
      /enrollment
      /payment
      /video
    /store
    /queue
    /provider
      /payment
      /video
  /migrations
  go.mod

/frontend
  /app
  /components
  /pages
  /layouts
  /composables
  /stores
  /types
  package.json

/deploy
  /nginx

/ai
```

## Pros

- Scales from MVP to large product without rewriting the foundation
- Go backend is efficient for API-heavy marketplace traffic
- Nuxt is strong for SEO and content-heavy course pages
- Adapter pattern keeps deferred integrations from blocking delivery

## Cons

- More upfront structure than a quick prototype
- Requires discipline in contracts between frontend/backend/providers
- Docker-based local workflow adds setup complexity early

