# Test Scenarios Matrix

## P0 Critical Flows (must automate first)

1. Auth register/login
2. Catalog list and course detail load
3. Instructor creates published course
4. Student checkout session + enrollment confirm
5. My enrollments page reflects enrollment

## Matrix

| Area | Scenario | Level | Priority | Notes |
|---|---|---|---|---|
| Auth | Register success | Component/E2E | P0 | role selection student/instructor |
| Auth | Login success | Component/E2E | P0 | token/session set |
| Auth | Login failure | Component | P1 | error rendering |
| Catalog | Courses list renders items | Component/E2E | P0 | API `GET /courses` |
| Course Detail | Enroll success path | Component/E2E | P0 | checkout + confirm |
| Course Detail | Enroll blocked when anonymous | Component | P1 | shows login message |
| Instructor | Create course success | Component/E2E | P0 | instructor token required |
| Instructor | Create course as student rejected | Component | P1 | backend error handling |
| My Learning | Enrollments load | Component/E2E | P0 | API `GET /me/enrollments` |
| API client | Bearer header injected | Unit | P0 | `useApi` contract |
| Auth store | `setSession`/`clearSession` | Unit | P0 | state transitions |

## Test Data Strategy

- Use unique emails per run in E2E (`timestamp+random`).
- For component tests, use deterministic fixture payloads.
- Keep one seeded instructor/course from backend bootstrap as fallback.

## Selector Strategy

- Add stable `data-testid` attributes for critical controls:
  - login form
  - register form
  - enroll button
  - create-course submit button
  - enrollments list

Do not rely on visual text only for long-term selectors.

