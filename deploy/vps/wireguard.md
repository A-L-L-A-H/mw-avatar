# WireGuard Tunnel for RADAR VPS → Router Reachability (AV-026)

A public VPS cannot reach a MikroTik router behind private addressing/NAT. This guide
documents an approved WireGuard tunnel so the RADAR daemon on the VPS can make outbound
management connections to the router while keeping the router's web/API ports off the
public internet.

---

## Threat model

- **Router management MUST NOT be published to the public internet.** Do not DNAT 8728,
  8729, 80, 443, 8291 or any management port from the VPS public interface to the router.
- The tunnel is the **only** authorized path from the VPS to the router's management plane.
- The VPS is the **initiator** of the tunnel (persistent keepalive), but the router is the
  **endpoint** that owns the management services. Either role works; choose what your
  firewall policy allows.
- RADAR only needs **outbound** connectivity to the router through the tunnel:
  - REST API (HTTP/HTTPS, typically 80/443 on the router LAN address)
  - Winbox/API binary port 8728/8729 (future use; current code uses REST)
- The router does **not** need outbound connectivity to the VPS for RADAR collection.

---

## Network layout example

```
[ VPS (public IP) ] -- WireGuard (UDP/51820) -- [ Router LAN (10.0.0.0/24) ]
       10.10.10.1                                  10.10.10.2
                                                 10.0.0.1 (mgmt)
```

- `10.10.10.0/24` is the tunnel subnet (choose any RFC 1918 /24).
- The router's LAN management IP is `10.0.0.1`.
- RADAR on the VPS will configure its router profile with `host: 10.0.0.1`,
  `protocol: http` or `https`, `port: 80` or `443`.

---

## RouterOS WireGuard setup (CLI)

```routeros
# 1. Generate keys on the router (keep private; share public)
/interface wireguard
add name=radar-tunnel listen-port=51820 mtu=1420

# Generate key pair (run on router or offline and paste):
/interface wireguard
set radar-tunnel private-key="<router-private-key>"

# 2. Add the VPS as a peer
/interface wireguard peers
add interface=radar-tunnel public-key="<vps-public-key>" \
    allowed-address=10.10.10.1/32 endpoint-address=<VPS-PUBLIC-IP> \
    endpoint-port=51820 persistent-keepalive=25

# 3. Assign tunnel address on router
/ip address add address=10.10.10.2/24 interface=radar-tunnel

# 4. Allow management access ONLY from the tunnel IP
/ip firewall filter
add chain=input action=accept protocol=tcp dst-port=80,443 src-address=10.10.10.1 \
    in-interface=radar-tunnel comment="RADAR VPS management"
add chain=input action=accept protocol=tcp dst-port=8728,8729 src-address=10.10.10.1 \
    in-interface=radar-tunnel comment="RADAR VPS Winbox/API"
# Deny everything else from the internet on management ports
add chain=input action=drop protocol=tcp dst-port=80,443,8728,8729 \
    in-interface-list=WAN comment="Block public management"

# 5. Ensure the LAN subnet is reachable through the tunnel (if not default)
# No extra routes needed if 10.0.0.0/24 is directly connected on router LAN.
```

---

## VPS WireGuard setup

### 1. Generate keys (run once, store securely)

```bash
# On the VPS (or any trusted machine)
wg genkey | tee /etc/wireguard/radar-private.key | wg pubkey > /etc/wireguard/radar-public.key
chmod 600 /etc/wireguard/radar-private.key
```

### 2. Create `/etc/wireguard/wg0.conf`

```ini
[Interface]
PrivateKey = <vps-private-key-from-above>
Address = 10.10.10.1/24
ListenPort = 51820
# PersistentKeepalive is on the peer side (router), not here.

[Peer]
PublicKey = <router-public-key>
AllowedIPs = 10.0.0.0/24, 10.10.10.2/32
# If router is behind NAT and cannot accept inbound, add:
# PersistentKeepalive = 25
Endpoint = <router-public-ip-or-ddns>:51820
```

### 3. Enable and start

```bash
systemctl enable --now wg-quick@wg0
# Or manually:
wg-quick up wg0
```

### 4. Verify

```bash
wg show
# Should show handshake, RX/TX bytes.
ping 10.0.0.1
# Should succeed.
```

---

## RADAR router profile via the tunnel

Once the tunnel is up, the router is reachable at its LAN IP (`10.0.0.1`).

**Via API:**

```bash
curl -X POST https://radar.example.com/api/v1/routers \
  -H "Authorization: Bearer <token>" -H "Content-Type: application/json" \
  -d '{
    "id": "rtr-main",
    "name": "Main Office Router",
    "vendor": "mikrotik",
    "host": "10.0.0.1",
    "protocol": "http",
    "port": 80,
    "username": "radar-collector",
    "password": "strong-random-password",
    "pollIntervalSec": 60,
    "enabled": true
  }'
```

**Via UI:** Settings → Routers → Add Router, fill the same fields.

The daemon on the VPS will poll `http://10.0.0.1:80/rest/...` through the WireGuard tunnel.

---

## Firewall / Security notes

- **VPS side:** Only expose HTTPS (443) and WireGuard (UDP/51820) on the public interface.
  The RADAR daemon listens on `127.0.0.1:8787` (or your chosen loopback) and Caddy terminates TLS.
- **Router side:** The router's firewall filter (shown above) ensures management ports accept
  **only** from the tunnel IP `10.10.10.1`. No port is opened on the WAN interface.
- **CIDR on RADAR:** The router profile does NOT need `syslogAllowedCidrs` or `netflowAllowedCidrs`
  to include the tunnel subnet unless the router **pushes** syslog/NetFlow to the VPS. The current
  implementation only pulls from the router, so no inbound UDP is required.
- **Key rotation:** Rotate WireGuard keys by generating new pairs and updating both ends.
  No RADAR data is affected.

---

## Troubleshooting

| Symptom | Check |
|---|---|
| `wg show` shows no handshake | Both ends have correct public keys, endpoints, and ports. Firewall allows UDP/51820. |
| Handshake works but `ping 10.0.0.1` fails | Router allows ICMP from `10.10.10.1` in `input` chain. `allowed-address` includes `10.10.10.1/32`. |
| RADAR reports "router unreachable" | VPS can `curl http://10.0.0.1/rest/system/identity` → 200. Router firewall allows `10.10.10.1` on port 80/443. |
| RADAR shows TLS error with `protocol: https` | Router has a valid certificate for `10.0.0.1` (unlikely); use `http` or add the CA to the VPS trust store. |

---

## Future: AV-028 Edge Collector

When an edge collector runs inside the customer network (AV-028), it will make an **outbound**
mTLS connection to the VPS. At that point the VPS no longer needs WireGuard for collection,
but the tunnel may remain for administrative access.

---

## Security reminder

- Never publish router management ports to the internet.
- Never put router credentials in shell history, URLs, or process arguments.
- Keep the VPS `radar-private.key` protected (mode 600, root-only).
- RADAR's own encryption key (`RADAR_ENCRYPTION_KEY` or `<db>.key`) is **separate** from
  the WireGuard keys and is managed by the installer/service.
