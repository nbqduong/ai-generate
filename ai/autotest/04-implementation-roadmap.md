# Implementation Roadmap

## Phase 1: Foundation

- Add Vitest, Vue Test Utils, Nuxt test utils, Playwright.
- Add `vitest.config.ts`.
- Add `playwright.config.ts`.
- Add npm scripts for unit, typecheck, and E2E.

Deliverable:

- `npm run test`
- `npm run typecheck`
- `npm run test:e2e`

## Phase 2: Cheap High-Value Tests

Implement first:

- `useAuth` unit tests
- `useApi` unit tests
- catalog page render test
- login page success/failure test

Deliverable:

- fast test suite under 30 seconds locally

## Phase 3: E2E Smoke Path

Create Playwright test covering:

1. open `/courses`
2. register student
3. login student
4. open seeded course
5. enroll
6. verify `/me/enrollments`

Deliverable:

- one deterministic smoke test that gates deployment

## Phase 4: Instructor Flow

Add E2E test:

1. login as demo instructor
2. create new course
3. verify course appears in catalog

Deliverable:

- instructor publishing path covered

## Phase 5: Hardening

- add trace/video artifacts for failures
- add retries only for E2E, not unit tests
- parallelize safe tests
- optional screenshot snapshots for core pages

## Recommended Command Mapping

Update frontend scripts:

- `npm run test`: unit/component suite
- `npm run test:e2e`: browser suite
- `npm run test:all`: typecheck + unit + e2e

Update Taskfile:

- `task test`: backend tests + frontend unit tests
- `task test:e2e`: launch stack + run Playwright
- `task test:all`: backend + frontend + e2e

