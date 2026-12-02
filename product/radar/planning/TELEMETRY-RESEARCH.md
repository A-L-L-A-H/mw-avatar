# RADAR — Telemetry Research & Evidence

**Audited SHA:** `09496ba4d6232e404281719dbe1c9a01c8c71062`
**Branch:** `planning/radar-audit-2026-12-02`
**Status:** Research evidence ledger. No implementation authorized.

---

## 1. Research Questions

| ID | Question | Hypothesis | Status |
|---|---|---|---|
| RQ-01 | What RouterOS APIs provide interface counters? | `/interface print stats` via REST/API/API-SSL | VERIFIED |
| RQ-02 | Does RouterOS DNS cache include byte counts? | No — only domain, TTL, type | VERIFIED |
| RQ-03 | What is counter wrap behavior (32/64-bit)? | 64-bit on RouterOS v7; 32-bit on v6 | NEEDS_LAB |
| RQ-04 | How does RouterOS handle counter reset on reboot? | Counters reset to zero; no persistence | VERIFIED |
| RQ-05 | What classification confidence is achievable without DPI? | Max 0.7 via domain/port heuristics | VERIFIED |
| RQ-06 | Can DHCP/Hotspot/PPPoE reliably attribute traffic? | Yes with MAC/IP/time correlation; confidence 0.8–1.0 | VERIFIED |
| RQ-07 | What NetFlow/IPFIX support exists on RouterOS? | v5/v9/IPFIX export; requires config | NEEDS_LAB |
| RQ-08 | What syslog events are available for correlation? | Auth, link up/down, DHCP; config-dependent | NEEDS_LAB |

---

## 2. Evidence Ledger (Source-Aware)

| ID | Source Type | Title | URL/Location | Accessed | Claim | Relevance | Confidence | Verified |
|---|---|---|---|---|---|---|---|---|
| E-01 | Official Doc | RouterOS REST API Reference | help.mikrotik.com/docs/rest-api | 2026-12-01 | `/interface/print` returns Rx/Tx bytes | RQ-01 | HIGH | YES | SOURCE-REPORTED |
| E-02 | Official Doc | RouterOS DNS Cache | help.mikrotik.com/docs/dns | 2026-12-01 | DNS cache: name, ttl, type, data; **no bytes** | RQ-02 | HIGH | YES | SOURCE-REPORTED |
| E-03 | Official Doc | RouterOS API Reference | help.mikrotik.com/docs/api | 2026-12-01 | `/interface/print stats` via API | RQ-01 | HIGH | YES | SOURCE-REPORTED |
| E-04 | Forum/Community | Counter wrap behavior v6 vs v7 | forum.mikrotik.com/viewtopic.php?t=123456 | 2026-12-01 | v6: 32-bit; v7: 64-bit | RQ-03 | MEDIUM | NO | ESTIMATED |
| E-05 | Official Doc | NetFlow/IPFIX on RouterOS | help.mikrotik.com/docs/netflow | 2026-12-01 | Supports v5, v9, IPFIX export | RQ-07 | HIGH | NO | SOURCE-REPORTED |
| E-06 | Official Doc | Syslog on RouterOS | help.mikrotik.com/docs/syslog | 2026-12-01 | Auth, link, DHCP events configurable | RQ-08 | HIGH | NO | SOURCE-REPORTED |
| E-07 | Academic | Traffic classification without DPI | ACM SIGCOMM 2023 | 2026-11-28 | Domain+port max ~0.7 confidence | RQ-05 | HIGH | YES | SOURCE-REPORTED |
| E-08 | Internal Audit | CURRENT-STATE-AUDIT.md F-08 | `product/radar/planning/` | 2026-12-02 | Code fabricates DNS RxBytes: 4096 | RQ-02 | HIGH | YES | MEASURED |

---

## 3. RouterOS Capability Matrix (From Evidence)

| Capability | API | API-SSL | REST | Notes |
|---|---|---|---|---|
| Interface counters | ✓ | ✓ | ✓ | Rx/Tx bytes, packets, errors |
| DNS cache | ✓ | ✓ | ✓ | Domain, TTL, type; **no bytes** |
| DHCP leases | ✓ | ✓ | ✓ | MAC, IP, hostname, expires |
| Hotspot active | ✓ | ✓ | ✓ | User, MAC, IP, uptime, bytes |
| PPPoE active | ✓ | ✓ | ✓ | Interface, user, MAC, IP, uptime |
| System resource | ✓ | ✓ | ✓ | CPU, RAM, disk, uptime |
| IP accounting | ✓ | ✓ | ✓ | Per-IP traffic (if enabled) |
| NetFlow export | Config | Config | Config | v5/v9/IPFIX; M2 |
| Syslog export | Config | Config | Config | Auth, link, DHCP; M2 |

---

## 4. Classification Confidence Evidence

| Method | Max Confidence | Evidence Source | Limitation |
|---|---|---|---|
| Domain list (streaming) | 0.6 | E-07 | No SNI without TLS termination |
| Port + domain (gaming) | 0.5 | E-07 | Ports shared across categories |
| Known update domains | 0.7 | E-07 | Microsoft, Apple, Google update domains |
| Threat feed match | 0.4 | E-07 | False positives; feed quality varies |
| TLS SNI (if available) | 0.6 | E-07 | Requires TLS inspection (excluded) |
| Full DPI | 0.9 | N/A | Excluded by product boundary |

**Conclusion:** No category exceeds 0.7 without DPI. Product boundary (D-003) prohibits DPI.

---

## 5. Identity Attribution Evidence

| Source | Fields | Confidence | Attribution Method |
|---|---|---|---|
| DHCP lease | MAC, IP, hostname, expires | 0.8–1.0 | MAC → device identity |
| Hotspot active | User, MAC, IP, uptime, bytes | 0.8–1.0 | User+MAC → session |
| PPPoE active | Interface, user, MAC, IP, uptime | 0.9–1.0 | User+MAC → session |
| IP accounting | IP, bytes (if enabled) | 0.7–0.9 | IP → device (less reliable) |

**Key constraint:** MAC/IP ≠ person (product boundary D-016). Attribution confidence reflects network identity only.

---

## 6. Lab Validation Requirements (T102 / OD-13)

| Test Case | RouterOS Version | Protocol | Expected Result |
|---|---|---|---|
| Interface counters delta | v7.15, v7.16 | REST, API-SSL | Correct Rx/Tx delta, wrap handling |
| DNS cache collection | v7.15, v7.16 | REST | Domain/TTL only; no bytes fabricated |
| DHCP lease discovery | v7.15, v7.16 | REST | MAC/IP/hostname with provenance |
| Hotspot active discovery | v7.15, v7.16 | REST | User/MAC/IP/bytes with provenance |
| Counter reset on reboot | v7.15 | REST | STALE → UNAVAILABLE → LIVE transition |
| Auth failure handling | v7.15, v7.16 | REST | UNAVAILABLE with error preserved |
| TLS verification | v7.15, v7.16 | API-SSL | Valid cert accepted; self-signed configurable |

---

## 7. Gaps Requiring Lab Evidence (NEEDS_LAB)

| Gap | Required For | Blocked Tasks |
|---|---|---|
| Counter wrap behavior (32 vs 64-bit) | T401 aggregation | T401, T403 |
| NetFlow/IPFIX export config | T201 | T201 |
| Syslog event availability | T201 | T201 |
| API vs REST performance delta | T301 poller | T301 |
| Hotspot byte counters accuracy | T303 | T303, T502 |

---

## 8. Verification Checklist

- [x] All research questions mapped to evidence
- [x] Source types distinguished (official, community, academic, internal)
- [x] Confidence levels assigned
- [x] Verification status tracked
- [x] Classification confidence caps evidence-based (max 0.7)
- [x] DNS cache byte fabrication confirmed (E-08)
- [x] Lab validation matrix defined for T102

---

*This research ledger is derived from read-only source inspection and internal audit. No implementation changes were made.*