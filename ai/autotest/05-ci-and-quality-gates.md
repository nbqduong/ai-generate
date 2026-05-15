# CI and Quality Gates

## Local Quality Gates

Before opening a PR:

```sh
task test
task test:e2e
```

## CI Pipeline

Recommended jobs:

1. Backend unit tests
2. Frontend unit/component tests
3. Frontend typecheck
4. Docker Compose smoke stack
5. Playwright E2E smoke

## Required Merge Gates

Required now:

- backend tests pass
- frontend unit tests pass
- Playwright smoke test passes

Required later:

- typecheck passes
- lint passes
- no critical accessibility violations

## Artifacts to Keep on Failure

For Playwright:

- trace
- screenshot
- video
- browser console logs

## Suggested Playwright Policy

- Chromium required on every PR.
- Firefox/WebKit nightly or pre-release only, unless browser support is a product requirement.
- Retries: `1` in CI, `0` locally.
- Workers: `1` initially while the backend uses shared state; increase after test isolation improves.

## Docker Compose E2E Pattern

Use one of these patterns:

### Pattern A: Host-run Playwright

- `task launch`
- run Playwright from host
- simplest if Node/browser deps exist on host

### Pattern B: Container-run Playwright

- `task launch`
- run a Playwright container on the Compose network
- best for reproducible CI

Recommended for this repo: Pattern B.

## Example Taskfile Additions

```yaml
test:e2e:
  desc: Run Playwright tests against Docker Compose stack
  cmds:
    - docker compose up -d --build
    - docker compose run --rm frontend-e2e npm run test:e2e

test:all:
  desc: Run all automated tests
  cmds:
    - task: test
    - task: test:e2e
```

