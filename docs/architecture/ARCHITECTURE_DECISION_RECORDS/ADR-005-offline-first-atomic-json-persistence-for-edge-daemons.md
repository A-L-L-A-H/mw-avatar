# ADR-005: Offline-First Atomic JSON Persistence (`0600` + `.bak`) for Local `RADAR` & `E-ISP` Daemons

- **Status**: Accepted
- **Date**: 2026-12-01
- **Drivers**: Zero-dependency single-binary deployment on low-RAM Indonesian RT/RW Net hardware (Armbian STB, Raspberry Pi, old laptops), power-loss resilience, simple operator backups.

## Context
Both `apps/radar` (`internal/store/memory.go`) and `apps/e-isp` (`internal/eisp/ledger.go`) run locally on operator hardware with zero cloud database dependency. We evaluated whether to keep atomic JSON persistence or migrate immediately to PostgreSQL or SQLite.

## Options Considered
1. **Require PostgreSQL / Docker Compose on Operator Host**: Too heavy for `$20` Armbian STBs and non-DBA RT/RW Net technicians; breaks "copy 1 binary and run" ergonomics.
2. **Immediate Migration to SQLite (`CGO` or pure-Go driver)**: Good for large datasets (`> 2,000` subscribers), but adds driver/migration complexity before any operator hits JSON write limits.
3. **Keep Atomic Temp-File + `fsync` + Rename JSON + Automatic `.bak` Snapshots Behind Go Store Interface (Chosen)**: Maintain zero-dependency single static Go binaries (`CGO_ENABLED=0`), harden writes with `fsync` + pre-write `.bak` copies (`0600`), and enforce bounded observation caps (`max 2,000`).

## Decision
Adopt **Option 3** now, with a clean storage interface boundary preserving an effortless future swap to pure-Go SQLite (WAL mode).

## Rationale
- **Unbeatable Field Ergonomics**: Operators deploy one static binary (`< 15 MB`) and back up their entire ISP ledger by copying one human-inspectable `eisp-ledger.json` file.
- **Power-Loss Safety**: Atomic temp-file write + `fsync` + `os.Rename` + retained `.bak` prevents torn writes during Indonesian grid brownouts.
- **Right-Sized Performance**: For target RT/RW Net scale (`30–500` subscribers), full JSON serialize+rename takes `< 25ms`.

## Trade-Offs & Consequences
- **Trade-Off**: Full-file rewrite does not scale smoothly past `~1,500–2,000` subscribers with multi-year invoice history or very high SD-card write frequency.
- **Mitigation**: Debounce non-financial RADAR observation flushes (every `5s`), while keeping immediate `fsync` strictly on E-ISP financial mutations.

## Revisit Conditions
- Migrate local Go persistence to pure-Go embedded **SQLite (WAL mode)** when any real operator exceeds `1,000` active subscribers OR `LT-03` benchmark shows P99 ledger write latency `> 150ms`.
