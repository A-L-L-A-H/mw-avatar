# ADR-002: Firestore Client SDK + Eight-Pillar Security Rules + Stateless Server Webhook Proxy

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: AI Studio Starter Tier IAM constraints, atomic multi-document integrity (`PROP-04a`), zero-PII public brief status tracking (`PROP-01`), minimal ops overhead.

## Context
AVATAR stores Workshop Operations (`/admins`, `/inquiries`, `/projects`) in Cloud Firestore Enterprise (`ai-studio-mwavatar-9c19adb0-5292-42f8-a848-57ea972a4f5b`). We need:
1. Atomic `Inquiry → Project` conversion without duplicate projects.
2. Public inquiry creation with rate limiting, owner webhook alerts, and zero-PII `AVT-XXXXXX` status lookup.
3. Full compatibility with both Google-hosted Starter Tier projects (where `firebase-admin` IAM operations for server-side Firestore access are unavailable) and self-hosted Blaze projects.

## Options Considered
1. **Server-Side `firebase-admin` SDK for All Firestore Reads/Writes**: Breaks on Starter Tier projects lacking IAM service account permissions and duplicates auth checks in every route handler.
2. **Pure Client-Side Firestore Only (No Server Route)**: Works on Starter Tier, but cannot run IP rate limiting, honeypot inspection, or send secret-authenticated owner alert webhooks (`AVATAR_ALERT_WEBHOOK_URL`).
3. **Client SDK + Eight-Pillar `firestore.rules` + Deterministic Lock Docs + Server Pre-Flight & Webhook Proxy (Chosen)**: Execute atomic `writeBatch` operations via Firebase Client SDK strictly governed by ESLint-verified `firestore.rules` (using `/inquiry_conversion_locks/{inquiryId}` and zero-PII `/inquiry_status/{lookupHash}`), while routing pre-flight validation, IP rate limiting, and non-blocking owner webhook dispatch through Next.js API routes.

## Decision
Adopt **Option 3**.

## Rationale
- **Works Universally**: Zero reliance on unavailable Starter Tier IAM credentials while preserving 100% server-enforced security via `firestore.rules`.
- **Database-Enforced 1:1 Idempotency**: Creating `/inquiry_conversion_locks/{inquiryId}` with `allow create: if isAdmin() && !exists(...)` inside the same `writeBatch` guarantees zero duplicate projects under concurrent clicks.
- **Secret Isolation**: Webhook URLs (`AVATAR_ALERT_WEBHOOK_URL`) remain strictly server-side in `apps/web/app/api/inquiries/*`.

## Trade-Offs & Consequences
- **Trade-Off**: A determined attacker who inspects browser JS could bypass `/api/inquiries` IP throttling and write directly to `/inquiries` (still strictly constrained by `firestore.rules` field lengths, `status == 'new'`, and `priority == 'medium'`).
- **Mitigation**: Enable Firebase App Check when scaling publicly, or promote `/api/inquiries` to server-side Admin SDK writes ONLY if AVATAR migrates to a dedicated GCP Blaze project with full IAM.

## Revisit Conditions
- Revisit server-side `firebase-admin` writes if bot spam directly targeting Firestore client SDK exceeds `20+` fake inquiries/week despite App Check.
