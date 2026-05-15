# Objectives and Principles

## Goals

- Prevent regressions in key user flows (auth, catalog browse, enroll).
- Catch UI contract mismatches with backend early.
- Keep test runtime fast enough for local development and CI.
- Add tests incrementally without freezing feature work.

## Principles

- Prioritize business-risk flows before broad visual or low-value tests.
- Keep unit/integration tests cheap; keep E2E tests targeted and stable.
- Mock only at clear boundaries (network/provider edges), not everywhere.
- Make tests deterministic (fixed selectors, stable fixtures, seeded state).
- Enforce minimum quality gates in CI before merge.

## Scope (Current App)

Current pages and composables to cover first:

- `pages/auth/login.vue`
- `pages/auth/register.vue`
- `pages/courses/index.vue`
- `pages/courses/[slug].vue`
- `pages/instructor/index.vue`
- `pages/me/enrollments.vue`
- `composables/useApi.ts`
- `composables/useAuth.ts`

