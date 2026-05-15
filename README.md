# Udemy-like Marketplace (Bootstrap)

Initial baseline for:

- Frontend: Nuxt 3 (`/frontend`)
- Backend: Go (`/backend`)
- Database: PostgreSQL
- Cache: Redis
- Provider adapters (mock): payment + video

## Commands

- `task launch`: build and run all services in background
- `task "launch dev"` (or `task dev`): build and run with attached logs
- `task logs`: follow logs after detached launch
- `task test`: run backend and frontend tests in containers
- `task migrate`: apply the current SQL schema to the running Postgres container
- `task down`: stop stack and remove volumes

## Demo Credentials

- Instructor: `instructor@example.com`
- Password: `password`

## Current MVP Scope

- Course catalog and detail pages
- Register/login
- Instructor course creation
- Mock checkout + enrollment confirmation
- Mock payment/video provider adapter shape
- PostgreSQL-backed storage with automatic schema bootstrap
- In-memory storage fallback if Postgres is unavailable at startup
