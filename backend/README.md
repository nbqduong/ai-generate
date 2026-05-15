# Backend Notes

This backend is currently wired with:

- HTTP API routes for auth, courses, checkout, and enrollments
- PostgreSQL store adapter (primary path)
- In-memory store adapter fallback if Postgres is unavailable
- Mock payment provider adapter
- SQL schema files in `migrations/` for PostgreSQL transition

## API Summary

- `GET /health`
- `POST /auth/register`
- `POST /auth/login`
- `GET /courses`
- `GET /courses/:slug`
- `POST /courses` (instructor token required)
- `POST /checkout/session` (auth required)
- `POST /enrollments/confirm` (auth required)
- `GET /me/enrollments` (auth required)

## Auth Model (temporary)

`Authorization: Bearer <user_id>`

This temporary token flow is for MVP wiring only and should be replaced with signed JWT in production hardening.
