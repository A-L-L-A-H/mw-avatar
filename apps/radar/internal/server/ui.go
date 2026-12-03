package server

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed ui.css
var uiCSS string

// reactUI holds the Vite React build output (index.html + hashed assets).
// A tracked placeholder keeps `go test` working on a clean checkout where the
// generated dist directory is gitignored; handleUI falls back to the inline UI
// when index.html is absent.
//
//go:embed all:dist
var reactFS embed.FS

func (h *Handler) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	trimmed := strings.TrimSpace(r.URL.Path)
	if trimmed != "/" && trimmed != "/index.html" {
		h.serveReactAsset(w, r)
		return
	}
	// Prefer the embedded React build when available.
	if index, err := fs.ReadFile(reactFS, "dist/index.html"); err == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(index)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uiHTML))
}

// serveReactAsset serves hashed Vite assets from the embedded dist tree.
func (h *Handler) serveReactAsset(w http.ResponseWriter, r *http.Request) {
	clean := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/"))
	if strings.Contains(clean, "..") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	name := strings.TrimPrefix(clean, "/")
	if !strings.HasPrefix(name, "assets/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	data, err := fs.ReadFile(reactFS, "dist/"+name)
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	switch {
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	default:
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

const uiHTML = `<!doctype html>
<html lang="id" data-theme="dark">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>RADAR Desktop</title>
<link rel="stylesheet" href="/ui.css" />
</head>
<body>
<header class="app-header">
  <span class="app-logo" aria-hidden="true">R</span>
  <span class="app-title">RADAR<span>.</span></span>
  <span class="app-header-meta">
    <span id="mode">OFFLINE-FIRST</span>
    <i class="split-bar" aria-hidden="true"></i>
    <span id="authState">MEMERIKSA...</span>
    <button class="button button-ghost hidden" id="logoutBtn">KELUAR</button>
  </span>
</header>

<main>
  <section id="onboarding" class="avatar-specimen-plate hidden">
    <div class="avatar-specimen-head"><span>SERIAL 001 · FIRST RUN</span><span>SETUP</span></div>
    <div class="avatar-specimen-body">
      <div class="section-kicker"><span>RADAR / ONBOARDING</span><span>SEMUA DATA DI KOMPUTER INI</span></div>
      <h2 style="font:900 42px/1 var(--display);margin:0">Selamat datang di RADAR.</h2>
      <p class="muted">Tiga langkah singkat. Tidak perlu browser, tidak perlu cloud, tidak ada persona AI.</p>

      <div class="steps">
        <i class="step on" id="st1"></i><i class="step" id="st2"></i><i class="step" id="st3"></i>
      </div>

      <div id="obStep1">
        <span class="mono-label">01 · AKUN ADMIN LOKAL</span>
        <label for="obUser">Username admin</label>
        <input id="obUser" autocomplete="username" placeholder="operator" />
        <label for="obEmail">Email (opsional)</label>
        <input id="obEmail" type="email" placeholder="ops@example.com" />
        <label for="obPass">Password (minimal 10 karakter)</label>
        <input id="obPass" type="password" autocomplete="new-password" />
        <div class="actions"><button class="button button-merah" id="obNext1">LANJUT</button></div>
      </div>

      <div id="obStep2" class="hidden">
        <span class="mono-label">02 · ROUTER MIKROTIK (OPSIONAL)</span>
        <p class="muted">Isi kalau sudah punya router. Bisa dilewati dan diisi nanti.</p>
        <label for="obSetupToken">Setup Token (jika dari installer VPS)</label>
        <input id="obSetupToken" type="password" placeholder="tempel token dari install.sh" />
        <p class="muted">Token ini dicetak oleh <code>deploy/vps/install.sh</code> dan hanya diperlukan saat setup dari jaringan non-lokal.</p>
        <div class="form-grid">
          <div><label for="obRouterName">Nama router</label><input id="obRouterName" placeholder="MikroTik Utama" /></div>
          <div><label for="obRouterHost">IP / host router</label><input id="obRouterHost" placeholder="192.168.88.1" /></div>
          <div><label for="obRouterProto">Protocol</label><select id="obRouterProto"><option value="http">HTTP</option><option value="https">HTTPS</option></select></div>
          <div><label for="obRouterPort">Port REST</label><input id="obRouterPort" type="number" value="80" /></div>
          <div><label for="obRouterUser">Username router</label><input id="obRouterUser" placeholder="radar-readonly" /></div>
          <div><label for="obRouterPass">Password router (opsional)</label><input id="obRouterPass" type="password" placeholder="••••••••" /></div>
        </div>
        <div class="actions">
          <button class="button button-ghost" id="obBack2">KEMBALI</button>
          <button class="button button-merah" id="obFinish">SELESAIKAN SETUP</button>
        </div>
      </div>

      <div id="obDone" class="hidden">
        <span class="mono-label">03 · SELESAI</span>
        <div class="avatar-notice avatar-notice-ok">
          <span class="avatar-status-label avatar-status-ok"><span class="avatar-status-bar"></span><span>OK · SETUP TERVERIFIKASI</span></span>
          <div class="avatar-notice-body"><p>Akun admin dan preferensi router tersimpan di perangkat ini. Buka dashboard untuk mulai membaca telemetry.</p></div>
        </div>
        <div class="actions"><button class="button button-dark" id="obStart">BUKA DASHBOARD</button></div>
      </div>

      <div class="error" id="obError"></div>
    </div>
    <div class="avatar-specimen-foot"><span>RADIUS 0PX · TOUCH 44PX</span><span>OFFLINE-FIRST</span></div>
  </section>

  <section id="login" class="avatar-specimen-plate hidden">
    <div class="avatar-specimen-head"><span>SERIAL 002 · ACCESS GATE</span><span>AUTH</span></div>
    <div class="avatar-specimen-body">
      <div class="section-kicker"><span>RADAR / ACCESS GATE</span><span>BEARER SESSION</span></div>
      <h2 style="font:900 42px/1 var(--display);margin:0">Masuk.</h2>
      <p class="muted">Gunakan akun admin yang dibuat saat onboarding pertama.</p>
      <label for="loginUser">Username</label>
      <input id="loginUser" autocomplete="username" />
      <label for="loginPass">Password</label>
      <input id="loginPass" type="password" autocomplete="current-password" />
      <div class="avatar-notice avatar-notice-alert hidden" id="loginNotice">
        <span class="avatar-status-label avatar-status-alert"><span class="avatar-status-bar"></span><span>ALERT · LOGIN GAGAL</span></span>
        <div class="avatar-notice-body"><p id="loginError"></p></div>
      </div>
      <div class="actions"><button class="button button-merah" id="loginBtn">MASUK</button></div>
    </div>
    <div class="avatar-specimen-foot"><span>PBKDF2 · 120K ITERATION</span><span>HMAC SESSION</span></div>
  </section>

  <section id="dashboard" class="hidden">
    <div class="section-kicker"><span>RADAR / TELEMETRY BENCH</span><span id="dashMeta">LIVE VIEW</span></div>
    <section class="avatar-instrument-bay">
      <header class="avatar-instrument-head">
        <span class="avatar-instrument-kicker">INSTRUMENT BAY · OBSIDIAN CHASSIS</span>
        <span class="avatar-status-label avatar-status-ok"><span class="avatar-status-bar"></span><span id="engineStatus">NOMINAL</span></span>
      </header>
      <div class="avatar-instrument-body">
        <div class="metrics-grid" id="stats"></div>
        <div class="avatar-divider"><span class="avatar-divider-line"></span><span class="avatar-divider-label">CATEGORY / ROUTER / DEVICE</span><span class="avatar-divider-line"></span></div>
        <div class="panel-grid">
          <div>
            <span class="mono-label">RINGKASAN KATEGORI</span>
            <div id="cats"></div>
          </div>
          <div>
            <span class="mono-label">ROUTER</span>
            <div id="routers"></div>
          </div>
          <div>
            <span class="mono-label">PERANGKAT</span>
            <div id="devices"></div>
          </div>
        </div>
      </div>
    </section>
  </section>
</main>

<footer class="app-footer"><span>RADAR DESKTOP · FILE 001</span><span id="footerStatus">06°S · OFFLINE-FIRST</span></footer>

<script>
const $ = id => document.getElementById(id);
let token = localStorage.getItem('radar_token') || '';

function esc(v) {
  return String(v ?? '').replace(/[&<>'"]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;',"'":'&#39;','"':'&quot;'}[c]));
}

function setScreen(name) {
  ['onboarding','login','dashboard'].forEach(s => $(s).classList.toggle('hidden', s !== name));
}

async function api(path, opts = {}) {
  const headers = { Accept: 'application/json', ...(opts.headers || {}) };
  if (opts.body) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = 'Bearer ' + token;
  const res = await fetch(path, { ...opts, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || 'Request gagal');
  return data;
}

function fmtBytes(n) {
  if (n < 1024) return n + ' B';
  const units = ['KB','MB','GB','TB'];
  let i = -1;
  do { n /= 1024; i++; } while (n >= 1024 && i < units.length - 1);
  return n.toFixed(1) + ' ' + units[i];
}

function setSteps(n) {
  [1,2,3].forEach(i => $('st' + i).classList.toggle('on', i <= n));
}

async function init() {
  try {
    const st = await api('/api/v1/setup/status');
    $('mode').textContent = st.dataMode === 'demo-seeded' ? 'DEMO SEEDED' : 'LIVE';
    $('dashMeta').textContent = st.dataMode === 'demo-seeded' ? 'DEMO VIEW' : 'LIVE VIEW';
    if (st.needsSetup) {
      setScreen('onboarding');
      setSteps(1);
      $('authState').textContent = 'SETUP PERTAMA';
      return;
    }
    if (!token) {
      setScreen('login');
      $('authState').textContent = 'BELUM MASUK';
      return;
    }
    try {
      await api('/api/v1/auth/me');
      $('authState').textContent = 'MASUK';
      $('logoutBtn').classList.remove('hidden');
      setScreen('dashboard');
      await loadDashboard();
    } catch {
      token = '';
      localStorage.removeItem('radar_token');
      setScreen('login');
      $('authState').textContent = 'SESI HABIS';
    }
  } catch (err) {
    setScreen('login');
    $('authState').textContent = 'GAGAL MEMERIKSA';
    $('loginNotice').classList.remove('hidden');
    $('loginError').textContent = err.message;
  }
}

$('obNext1').onclick = () => {
  const u = $('obUser').value.trim();
  const p = $('obPass').value;
  if (u.length < 3) { $('obError').textContent = 'Username minimal 3 karakter.'; return; }
  if (p.length < 10) { $('obError').textContent = 'Password minimal 10 karakter.'; return; }
  $('obError').textContent = '';
  $('obStep1').classList.add('hidden');
  $('obStep2').classList.remove('hidden');
  setSteps(2);
};

$('obBack2').onclick = () => {
  $('obStep2').classList.add('hidden');
  $('obStep1').classList.remove('hidden');
  setSteps(1);
};

$('obFinish').onclick = async () => {
  const btn = $('obFinish');
  btn.disabled = true;
  $('obError').textContent = '';
  try {
    const host = $('obRouterHost').value.trim();
    const payload = {
      username: $('obUser').value.trim(),
      email: $('obEmail').value.trim(),
      password: $('obPass').value,
    };
    if (host) {
      payload.initialRouter = {
        name: $('obRouterName').value.trim() || 'MikroTik Utama',
        vendor: 'mikrotik',
        host: host,
        protocol: $('obRouterProto').value,
        port: Number($('obRouterPort').value) || 80,
        username: $('obRouterUser').value.trim(),
        pollIntervalSec: 60,
        enabled: true,
      };
    }
    const init = { method: 'POST', body: JSON.stringify(payload) };
    const setupToken = $('obSetupToken').value.trim();
    if (setupToken) init.headers = { 'X-Setup-Token': setupToken };
    const res = await api('/api/v1/setup/complete', init);
    token = res.token || '';
    if (token) localStorage.setItem('radar_token', token);
    $('obStep2').classList.add('hidden');
    $('obDone').classList.remove('hidden');
    setSteps(3);
  } catch (err) {
    $('obError').textContent = err.message;
  } finally {
    btn.disabled = false;
  }
};

$('obStart').onclick = async () => {
  $('authState').textContent = 'MASUK';
  $('logoutBtn').classList.remove('hidden');
  setScreen('dashboard');
  await loadDashboard();
};

$('loginBtn').onclick = async () => {
  const btn = $('loginBtn');
  btn.disabled = true;
  $('loginNotice').classList.add('hidden');
  try {
    const res = await api('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username: $('loginUser').value.trim(), password: $('loginPass').value }),
    });
    token = res.token || '';
    localStorage.setItem('radar_token', token);
    $('authState').textContent = 'MASUK';
    $('logoutBtn').classList.remove('hidden');
    setScreen('dashboard');
    await loadDashboard();
  } catch (err) {
    $('loginNotice').classList.remove('hidden');
    $('loginError').textContent = err.message;
  } finally {
    btn.disabled = false;
  }
};

$('logoutBtn').onclick = async () => {
  try { await api('/api/v1/auth/logout', { method: 'POST' }); } catch {}
  token = '';
  localStorage.removeItem('radar_token');
  $('authState').textContent = 'BELUM MASUK';
  $('logoutBtn').classList.add('hidden');
  setScreen('login');
};

async function loadDashboard() {
  try {
    const [overview, env, routers] = await Promise.all([
      api('/api/v1/overview'),
      api('/api/v1/environment'),
      api('/api/v1/routers'),
    ]);
    $('footerStatus').textContent = 'RADAR ' + esc(overview.version) + ' · ' + esc(env.dataMode);
    $('engineStatus').textContent = env.dataMode === 'demo-seeded' ? 'DEMO SEEDED' : 'NOMINAL · LIVE';
    $('stats').innerHTML = [
      metric('RX', fmtBytes(overview.totalRxBytes), 'OBSERVED RX'),
      metric('TX', fmtBytes(overview.totalTxBytes), 'OBSERVED TX'),
      metric('DEVICES', overview.activeDevices, 'MAPPED'),
      metric('SIGNALS', overview.totalSignals, 'METADATA'),
      metric('TOP CATEGORY', overview.topCategory, 'DOMAIN'),
      metric('PEAK HOUR', overview.peakHour, 'UTC'),
      metric('ROUTERS', (routers.routers || []).length, 'CONFIGURED'),
      metric('STORAGE', env.storage && env.storage.exists ? 'FILE' : 'MEMORY', env.storage && env.storage.exists ? esc(env.storage.filePath) : 'NO PERSIST'),
    ].join('');

    const cats = (overview.categories || []).map(c => [
      '<div style="margin-bottom:12px">',
      '<div class="category-row"><span>' + esc(c.category) + '</span><span>' + esc(c.sharePct) + '% · ' + fmtBytes(c.totalBytes) + '</span></div>',
      '<div class="category-bar"><i style="width:' + Math.max(2, Math.min(100, c.sharePct)) + '%"></i></div>',
      '<div class="muted">' + (c.topDomains || []).map(d => esc(d)).join(' · ') + '</div>',
      '</div>',
    ].join('')).join('');
    $('cats').innerHTML = cats || '<div class="avatar-empty-state"><span class="mono-label">EMPTY</span><h3>Belum ada data.</h3><p>Ingest log MikroTik atau hubungkan router untuk mengisi bench ini.</p></div>';

    const rs = (routers.routers || []).map(r => [
      '<div style="display:flex;justify-content:space-between;gap:12px;padding:10px 0;border-bottom:1px solid var(--line-on-dark)">',
      '<div><b>' + esc(r.name) + '</b><div class="muted">' + esc(r.host) + ' · ' + esc(r.protocol) + ':' + esc(r.port) + '</div></div>',
      '<span class="avatar-status-label ' + (r.enabled && r.lastCheckOk ? 'avatar-status-ok' : 'avatar-status-alert') + '"><span class="avatar-status-bar"></span><span>' + (r.enabled ? (r.lastCheckOk ? 'SEHAT' : 'GAGAL') : 'NONAKTIF') + '</span></span>',
      '</div>',
    ].join('')).join('');
    $('routers').innerHTML = rs || '<div class="avatar-empty-state"><span class="mono-label">EMPTY</span><h3>Belum ada router.</h3><p>Isi router saat onboarding atau tambahkan melalui API daemon.</p></div>';

    const ds = (overview.devices || []).slice(0, 10).map(d => [
      '<tr>',
      '<td>' + esc(d.label || d.hostname || d.ip) + '</td>',
      '<td>' + esc(d.ip) + '</td>',
      '<td>' + esc(d.topCategory) + '</td>',
      '<td>' + fmtBytes(d.rxBytes + d.txBytes) + '</td>',
      '</tr>',
    ].join('')).join('');
    $('devices').innerHTML = ds ? '<table><thead><tr><th>Perangkat</th><th>IP</th><th>Kategori</th><th>Total</th></tr></thead><tbody>' + ds + '</tbody></table>' : '<div class="avatar-empty-state"><span class="mono-label">EMPTY</span><h3>Belum ada perangkat.</h3><p>Telemetry akan muncul setelah log dibaca.</p></div>';
  } catch (err) {
    $('engineStatus').textContent = 'FAULT';
    $('footerStatus').textContent = 'GAGAL MEMUAT DATA';
  }
}

function metric(label, value, note) {
  return '<div class="avatar-metric-cell"><span class="avatar-metric-label">' + esc(label) + '</span><strong class="avatar-metric-value">' + esc(value) + '</strong><span class="avatar-metric-note">' + esc(note) + '</span></div>';
}

init();
</script>
</body>
</html>`

func (h *Handler) handleUICSS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uiCSS))
}
