# AVATAR Monorepo Architecture, Database Adapter Pattern & Firebase MVP Guide

## 1. Monorepo Layout
- `apps/web`: Next.js 16 (App Router, React 19, TypeScript 5.7, Tailwind CSS 4) bilingual public website (`en`/`id`), RADAR Live Workbench, rate-limited `/api/inquiries` validation route, and RBAC-protected Admin Console (`/[locale]/admin`).
- `apps/radar`: Zero-dependency Go 1.23+ offline-first MikroTik analytics daemon (`cmd/radar`, `internal/{auth,classifier,engine,envmon,mikrotik,model,router,server,store}`).
- `packages/ui`: Shared AVATAR design tokens (`tokens.css`, `tokens.json`) and operational React primitives (`@avatar/ui`) shared across public, admin, and Go template parity.

## 2. Database-Agnostic Adapter Architecture
Business logic and UI components never import Firebase directly:
- **Domain Models & Validation**: `apps/web/lib/domain/operations.ts` (pure TypeScript; zero database imports).
- **Repository Interfaces**: `apps/web/lib/repositories/interfaces.ts` (`InquiryRepository`, `ProjectRepository`, `OperationsDataProvider`).
- **Active MVP Adapter**: `apps/web/lib/adapters/firebase/{client.ts,repository.ts}` (Firestore + Firebase Auth).
- **Test / Portable Reference Adapter**: `apps/web/lib/repositories/memory-adapter.ts` (used by `node:test`).
- **Provider Factory**: `apps/web/lib/repositories/provider.ts` switches providers via `NEXT_PUBLIC_DB_PROVIDER`.

### Swapping to PostgreSQL / Supabase / SQLite / MySQL Later
1. Implement `OperationsDataProvider` under `apps/web/lib/adapters/<provider>/repository.ts` backed by server-side API routes or Drizzle/Prisma queries.
2. Add the provider key to `DatabaseProviderName` and `getOperationsProvider()`.
3. Keep `apps/web/lib/domain/operations.ts`, `components/admin/*`, and `ContactForm` unchanged.

## 3. Firebase MVP Security & Free-Tier Discipline
- **Schema Blueprint**: `/firebase-blueprint.json`
- **Deployed Security Rules**: `/firestore.rules` (audited via `npm run rules:lint` using `@firebase/eslint-plugin-security-rules`)
  - Default-deny catch-all at root.
  - Public visitors can only `create` a validated `/inquiries/{inquiryId}` with `status == 'new'`, `priority == 'medium'`, `assignedTo == ''`, and server timestamps (`request.time`).
  - Public visitors can never read, list, update, or delete inquiries or private notes.
  - Private internal notes live in split subcollection `/inquiries/{inquiryId}/notes/{noteId}` accessible strictly to verified admins (`isAdmin()`).
  - Admin access requires `email_verified == true` and either the bootstrapped owner email or an active `/admins/{uid}` record.
- **Firebase Free-Tier (Spark) Quotas & Cost Control**:
  - Cloud Firestore Spark plan: ~1 GiB storage, 50K reads/day, 20K writes/day, 20K deletes/day.
  - Queries in Admin Console load on demand and on explicit refresh (no unbounded real-time listeners across all subcollections), keeping daily read consumption minimal for small-team operations.
  - Never commit private service account keys; keep runtime secrets in environment settings and `.env.example` placeholders only.
