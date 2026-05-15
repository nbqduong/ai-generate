# DevOps + Task Strategy

## Current State Gap

Current `docker-compose.yml` and `Taskfile.yml` reference another project shape (`cpp-web`, `simulator`, Python backend).  
To support this Udemy-like marketplace, replace with a minimal stack:

- `frontend` (Nuxt)
- `backend` (Go)
- `postgres`
- `redis`

## Target Docker Compose (Concept)

Services:

1. `frontend`
   - build from `./frontend`
   - expose `3000`
   - depends on `backend`
2. `backend`
   - build from `./backend`
   - expose `8080`
   - depends on `postgres`, `redis`
3. `postgres`
   - image `postgres:16`
   - persistent volume
4. `redis`
   - image `redis:7-alpine`

## Environment Variables

### Backend

- `APP_ENV`
- `HTTP_PORT`
- `POSTGRES_DSN`
- `REDIS_ADDR`
- `JWT_SECRET`
- `PAYMENT_PROVIDER=mock`
- `VIDEO_PROVIDER=mock`

### Frontend

- `NUXT_PUBLIC_API_BASE_URL`

## Taskfile Commands

You requested:

- `task launch`
- `task launch dev`
- `task test`

Proposed mapping:

### `task launch`

- Build all images
- Start stack in detached mode
- Run database migrations

### `task launch dev`

- Start postgres + redis
- Start backend in live-reload mode
- Start frontend in dev mode

### `task test`

- Run backend tests
- Run frontend tests
- Optional: run API smoke tests

## Suggested Taskfile Shape

```yaml
version: "3"

tasks:
  launch:
    cmds:
      - docker compose up -d --build
      - docker compose exec backend ./bin/migrate up

  "launch dev":
    cmds:
      - docker compose up -d postgres redis
      - docker compose up backend frontend

  test:
    cmds:
      - docker compose run --rm backend go test ./...
      - docker compose run --rm frontend npm test
```

## CI/CD Direction (Later)

- Lint + test on PR
- Build backend/frontend images
- Push versioned images
- Deploy with environment overlays (staging/prod)

## Pros

- Predictable local workflow with 3 commands
- Environment-independent execution via Docker
- Easy onboarding for new contributors

## Cons

- Dev loop can be slower than host-native tooling
- Docker bind mount quirks may appear on some hosts

