# ADR-006: Consolidate Operations Domain & Repositories Exclusively Into `@avatar/db` (`F-12`)

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: Eliminate silent validation/schema drift between `apps/web` and `packages/db`, enforce single-owner domain rules.

## Context
Forensic repository inspection confirmed that `apps/web/lib/domain/*` and `apps/web/lib/repositories/*` duplicate domain types, validation logic, and repository abstractions already cleanly packaged inside `packages/db/src/*` (`@avatar/db`, already listed in `apps/web/next.config.mjs` `transpilePackages`).

## Options Considered
1. **Keep Both Copies Synchronized Manually**: Guaranteed source of silent validation bugs (already visible in discipline allowlist drift).
2. **Delete `packages/db` and Keep Code Inside `apps/web/lib`**: Loses clean storage-agnostic boundary and breaks future reuse by CLI tools or migration scripts.
3. **Make `@avatar/db` the Exclusive Single Source of Truth and Delete `apps/web` Duplicates (Chosen)**: Route all `apps/web` imports (`admin-shell`, `/contact`, `/api/inquiries`) exclusively to `@avatar/db`, merge tests into `packages/db/src/__tests__/`, and remove redundant `apps/web/lib/domain` & `apps/web/lib/repositories`.

## Decision
Adopt **Option 3 (`F-12`, P0)**.

## Rationale
- **Zero Drift Guarantee**: Validation lengths (`firebase-blueprint.json` ↔ `firestore.rules` ↔ `@avatar/db`) are maintained in one TypeScript module.
- **Cleaner Testability**: Pure domain services (such as `InquiryConversionService` and `MemoryOperationsAdapter`) run in milliseconds under `npm run test:db` without Next.js build overhead.

## Trade-Offs & Consequences
- **Trade-Off**: One-time import refactor across `~6` files in `apps/web`.
- **Positive**: Immediately removes dead/duplicate code and prevents future schema mismatches when adding `'e-isp'`/`'calo'` disciplines and atomic `writeBatch` conversions.

## Revisit Conditions
- None—single source of truth is a permanent monorepo invariant.
