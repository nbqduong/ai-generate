# Frontend Strategy (Nuxt)

## Goal

Build a Nuxt storefront and learning experience inspired by Udemy while keeping the implementation original and maintainable.

## Frontend Stack

- Nuxt 3
- Vue 3
- TypeScript
- Tailwind CSS
- Pinia
- Server-side rendering for catalog and course detail pages

## UX Scope (MVP)

### Public

- Home/catalog page
- Category browse
- Search results
- Course detail page
- Instructor profile preview

### Student

- Sign up/sign in
- My learning dashboard
- Course player page
- Lecture progress tracking

### Instructor

- Instructor dashboard
- Course creation
- Section and lecture editor
- Placeholder video upload flow
- Publish/unpublish flow

### Checkout

- Checkout redirect page
- Payment success page
- Payment canceled/failed page
- In placeholder mode, simulate checkout completion

## Recommended Page Structure

```text
/pages
  /index.vue
  /courses/index.vue
  /courses/[slug].vue
  /learn/[courseId].vue
  /auth/login.vue
  /auth/register.vue
  /instructor/index.vue
  /instructor/courses/new.vue
  /instructor/courses/[id]/edit.vue
  /checkout/success.vue
  /checkout/cancel.vue
```

## Component Strategy

Core components:

- `CourseCard`
- `CourseGrid`
- `CourseHero`
- `RatingSummary`
- `PriceBlock`
- `CurriculumList`
- `LecturePlayer`
- `InstructorCourseEditor`
- `VideoUploadPlaceholder`
- `CheckoutButton`

## Design Direction

Refer to Udemy for information architecture, not direct copying.

Use:

- Dense course cards
- Strong category navigation
- Clear course outcomes and curriculum
- Marketplace-style social proof
- Practical instructor tools

Avoid:

- Copying exact Udemy layouts, assets, colors, or wording
- Marketing-only landing page as the first screen
- Decorative UI that gets in the way of browsing courses

## API Client Strategy

Create a typed API wrapper:

```text
/composables/useApi.ts
/types/api.ts
```

Responsibilities:

- Base URL from runtime config
- Auth token handling
- Unified error handling
- Typed request/response helpers

## State Management

Pinia stores:

- `auth`
- `cart` or `checkout`
- `player`
- `instructorCourseDraft`

## Testing Strategy

- Component tests for course cards, curriculum, checkout button
- E2E smoke test:
  - browse course
  - register/login
  - simulate checkout
  - open course player
  - mark lecture complete

## Pros

- Nuxt gives strong SEO for catalog/course pages
- Clear page ownership helps frontend scale
- Placeholder flows let video/payment UI be built immediately

## Cons

- SSR requires careful auth and runtime config handling
- Instructor course builder can become complex if not scoped tightly

