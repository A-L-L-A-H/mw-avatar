# @avatar/ui — Shared Design System & Primitives

Shared visual contract for the AVATAR monorepo:

- `tokens.css`: Framework-agnostic CSS custom properties (palette, Split-A `22°` geometry, typography, light/dark operational status tokens). Imported by `apps/web/app/globals.css` and directly consumable by `apps/radar` web views or static templates without requiring React.
- `tokens.json`: Machine-readable palette and typography tokens for Go templates, CLI themes, or build scripts.
- `src/primitives.tsx`: Minimal React primitives (`AvatarSectionKicker`, `AvatarMetricCell`, `AvatarStatusLabel`, `AvatarEmptyState`) shared across `apps/web` public and operational Admin Dashboard views.
