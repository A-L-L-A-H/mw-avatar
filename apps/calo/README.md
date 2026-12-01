# AVATAR CALO (`apps/calo`)

Standalone public AI Gateway & absurd model router written in zero-dependency Go (stdlib only).

Exposes an OpenAI-compatible API (`/v1/models`, `/v1/chat/completions`, `/v1/keys/guest`, `/v1/keys/quota`) mapping five tongkrongan aliases — `calo-kilat`, `joki-naskah`, `dukun-kode`, `adem-adab`, and `penipu-halu` — with fair per-key RPM + daily quotas and automatic failover.

## Quick Start

```bash
# Run CALO standalone daemon on 127.0.0.1:8789
npm run calo:serve

# Inspect aliases or mint a guest key from CLI
cd apps/calo
go run ./cmd/calo models
go run ./cmd/calo keys
```
