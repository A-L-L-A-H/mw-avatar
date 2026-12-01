# AVATAR — SCALABILITY STRATEGY & LOAD TESTING PLAN

**Date**: 2026-12-01  
**Intellectual Honesty Statement**: **No production load test has been executed on AVATAR yet.** Every capacity figure below is explicitly documented as a **Capacity Assumption** or **Bottleneck Hypothesis** paired with a concrete verification test—never presented as proven benchmark evidence.

---

## 1. Realistic Capacity Assumptions (12-Month Horizon)

| Workload | Baseline Assumption (Early Stage) | Growth Assumption (12 Months) | Burst Pattern |
| :--- | :--- | :--- | :--- |
| **Public Web & `/about` Traffic** | `50–300` daily visits | `1,000–5,000` daily visits | Social/community launch spikes (`5–10x` for 2–4 hours) |
| **Public Inquiries (`/contact`)** | `5–30` briefs / month | `50–250` briefs / month | Low write volume; bot spam bursts (blocked by honeypot + IP limit) |
| **Admin Dashboard (`/admin`)** | `1–3` concurrent admins | `3–10` concurrent admins | Low read/write QPS; occasional batch project updates |
| **CALO Public MoE Gateway** | `50–500` completions / day | `2,000–15,000` completions / day | Evening developer coding spikes (`19:00–23:00 WIB`) |
| **Single Local `RADAR` Daemon** | `1` router, `20–100` LAN devices | `1–3` routers, `100–500` LAN devices | Peak evening streaming DNS bursts |
| **Single Local `E-ISP` Daemon** | `30–150` subscribers | `150–1,000` subscribers | Monthly billing due date (`tgl 18–22`: concentrated QRIS/cash settlements & batch isolir) |

---

## 2. Bottleneck Hypotheses & Scaling Responses

### Hypothesis B1 — Public Workbench Server Contention (Eliminated by `PROP-02`)
- **Current Bottleneck (Verified)**: `globalThis.__avatarRadarState` and `globalThis.__avatarEispState` share one mutable server singleton per Node process. Even `2` concurrent visitors corrupt state.
- **Architectural Fix**: Move public simulator execution strictly to visitor browsers (`PROP-02`). Public workbench compute scales **infinitely horizontally at zero server cost** because each browser executes its own deterministic TypeScript engine!

### Hypothesis B2 — CALO In-Memory Quota Drift Under Serverless Auto-Scaling
- **Bottleneck Hypothesis**: Under Cloud Run / Vercel multi-instance autoscaling (`> 1` container instance), `globalThis.__avatarCaloStore` splits RPM/Daily counters per container, allowing a caller to exceed fair limits by `N×` instances and splitting circuit breaker health state.
- **Scaling Path**:
  - **Stage 1 (Single Instance / Low Traffic)**: In-memory limiter + `reset-key` removal + IP-capped `mint-key` (`PROP-03a`).
  - **Stage 2 (Multi-Instance / Beta Growth `> 1,000 req/day`)**: Plug lightweight serverless KV (`CALO_KV_URL`, e.g., Upstash Redis REST) into `CaloRateLimiter` & `CaloLaneHealth` interface using atomic `INCR + EXPIRE` pipelines (`< 15ms` overhead).
- **Trigger to Upgrade**: Observed multi-instance quota leakage or `> 500` active daily guest keys.

### Hypothesis B3 — Firestore Unbounded List Reads on `/admin`
- **Bottleneck Hypothesis**: `listInquiries()` (`firebase/index.ts:135`) and `listProjects()` (`project-repository.ts:56`) currently fetch all documents without `limit()`. At `1,000+` historical inquiries, every `/admin` refresh burns `1,000+` read units and slows mobile rendering.
- **Scaling Path**: Add cursor-based pagination (`limit(50)` + `startAfter(lastDoc)`) + composite indexes `(status, createdAt DESC)` and `(discipline, updatedAt DESC)` before crossing `200` inquiries.

### Hypothesis B4 — Local Go Edge JSON Rewrite Latency (`E-ISP` & `RADAR`)
- **Bottleneck Hypothesis**: Both `RADAR` and `E-ISP` serialize the entire state struct to pretty-printed JSON (`json.MarshalIndent`) on every write.
  - At `2,000` RADAR observations (`~1.2 MB` JSON) or `300` E-ISP subscribers (`~400 KB` JSON), atomic write takes `< 15ms` on SSD/eMMC—completely fine.
  - **Ceiling Hypothesis**: Above `~1,500–2,000` E-ISP subscribers with `24+` months of invoices (`> 15 MB` JSON) OR continuous high-frequency syslog writes on slow SD cards (Armbian STB), full-file rewrite may cause `200–800ms` lock stalls and SD card write amplification.
- **Scaling Path (Do Not Build Prematurely)**:
  1. Compact JSON encoding (`json.Marshal` instead of indented) + periodic debounced flush (`every 5s` for RADAR observations; immediate flush strictly for E-ISP money mutations!).
  2. **Revisit Trigger (`ADR-005`)**: Migrate local Go persistence behind the existing store interface to pure-Go embedded **SQLite (WAL mode)** ONLY when operators exceed `1,000+` subscribers or `> 10,000` retained observations.

### Hypothesis B5 — CALO Upstream MoE Concurrency & Streaming Connections
- **Bottleneck Hypothesis**: Long-lived SSE streams (`5–25s` each) hold open Node.js HTTP connections; upstream provider RPM/TPM limits can throttle bursts.
- **Scaling Path**: Enforce `AbortController` cleanup on client disconnect, cap concurrent streams per guest key (`max 2 in-flight`), use 45s lane cooldown circuit breaker (`PROP-03b`), and return clean `429 Retry-After` backpressure rather than queueing indefinitely.

---

## 3. Concrete Load Testing Plan (Required Before Claiming Scale)

Before launching `EXP-01` (CALO Developer Beta) or onboarding `> 500`-subscriber E-ISP operators, execute these 4 reproducible tests:

| Test ID | Target | Tooling | Scenario | Pass Criterion |
| :---: | :--- | :--- | :--- | :--- |
| **LT-01** | Public Workbenches (`PROP-02`) | Playwright (`10` parallel contexts) | Simultaneous log ingest & QRIS settlement across 10 sessions | `0` cross-session leaks; `0` server `POST` calls in sandbox mode |
| **LT-02** | CALO SSE Streaming (`PROP-03b`) | `k6` / Node script (`20` concurrent keys, `100` reqs/min) | Mix of `stream: true`, simulated primary outage, and intentional quota-bust bursts | `100%` accurate `429` enforcement; `>= 99%` valid stream completion; `0` vendor string leaks; P95 TTFT `< 2.5s` (excluding upstream cold start) |
| **LT-03** | E-ISP Go Ledger Stress | `go test -bench` (`2,000` subscribers, `12` months = `24,000` invoices) | Concurrent billing cycle + cash/QRIS settlement + batch isolir dry-run | Ledger write P99 `< 150ms`; `0` data races under `go test -race ./...`; exact Rupiah invariant holds |
| **LT-04** | RADAR Go Syslog Burst | `go test -bench` (`500` lines/batch × `100` bursts) | High-rate log ingestion + concurrent anonymized CSV export | `0` race conditions (`-race`); RSS memory strictly bounded `< 128 MB` |
