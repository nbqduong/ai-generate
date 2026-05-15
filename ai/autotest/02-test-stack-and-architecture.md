# Test Stack and Architecture

## Recommended Stack

### Unit and Component Tests

- Test runner: Vitest
- Vue component testing: `@vue/test-utils`
- Nuxt test utilities: `@nuxt/test-utils`
- DOM environment: `happy-dom`

Why:

- Native fit for Vite/Nuxt.
- Fast local feedback.
- Good composable/component testing support.

### Browser E2E Tests

- Playwright

Why:

- Reliable browser automation.
- Good screenshot, trace, and video artifacts.
- Works well in Docker/CI.
- Can test real frontend + backend together.

### API Mocking for Frontend Integration Tests

- Prefer MSW (`msw`) for component/integration tests.
- Prefer real backend for E2E smoke tests.

## Target Test Layers

### Layer 1: Static Checks

- `nuxt typecheck`
- ESLint later, once coding standards settle.

### Layer 2: Unit Tests

Test:

- formatting helpers
- auth state behavior
- API client request construction

Current target:

- `useAuth`
- `useApi`

### Layer 3: Component/Page Integration Tests

Test pages with mocked API:

- login submits credentials and stores session
- register posts expected payload
- course catalog renders course cards
- course detail handles checkout success/failure
- instructor form sends create-course payload

### Layer 4: E2E Smoke Tests

Run against Docker Compose stack:

- home page renders
- catalog renders seeded course
- login as demo instructor
- create a course
- register/login student
- enroll in course through mock checkout
- my learning shows enrollment

## Suggested Frontend Folder Shape

```text
frontend/
  tests/
    unit/
      useAuth.test.ts
      useApi.test.ts
    components/
      course-catalog.test.ts
      auth-pages.test.ts
    e2e/
      marketplace-smoke.spec.ts
  vitest.config.ts
  playwright.config.ts
```

## Script Strategy

Add scripts:

```json
{
  "test": "vitest run",
  "test:watch": "vitest",
  "test:e2e": "playwright test",
  "test:e2e:ui": "playwright test --ui",
  "typecheck": "nuxt typecheck"
}
```

## Docker Strategy

Keep browser dependencies out of the normal Nuxt image at first.

Recommended:

- `frontend`: regular dev/runtime container
- `frontend-e2e`: Playwright test container using `mcr.microsoft.com/playwright`

This avoids bloating the app image with browser engines.

