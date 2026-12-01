import type { Locale } from '@/lib/i18n'

export function RadarOpsGrid({ locale }: { locale: Locale }) {
  return (
    <div className="radar-ops-grid" aria-label="RADAR daemon operational modules">
      <div className="radar-ops-card">
        <span className="radar-ops-meta">01 / FIRST-RUN SUPERUSER &amp; LEGACY SAFE</span>
        <h4>{locale === 'id' ? 'Onboarding Sekali Jalan' : 'One-Time Superuser Setup'}</h4>
        <p>
          {locale === 'id'
            ? 'Instalasi baru membuka setup superuser (PBKDF2-HMAC-SHA256) lalu otomatis terkunci. Snapshot v0.1.0 lama tetap terbaca utuh tanpa menghapus perangkat.'
            : 'Fresh installs guide initial superuser creation (PBKDF2-HMAC-SHA256) and lock out repeat claims. Existing v0.1.0 snapshots migrate cleanly without losing devices.'}
        </p>
      </div>
      <div className="radar-ops-card">
        <span className="radar-ops-meta">02 / ROUTER COLLECTOR ADAPTER</span>
        <h4>{locale === 'id' ? 'Profil MikroTik & Uji Koneksi' : 'MikroTik Profiles & Probing'}</h4>
        <p>
          {locale === 'id'
            ? 'Simpan profil router, uji konektivitas TCP/REST langsung (/api/v1/routers/test), dan jalankan polling berkala tanpa menyimpan password mentah di JSON.'
            : 'Persist validated router profiles, verify real TCP/REST reachability (/api/v1/routers/test), and run periodic polling without writing raw passwords to JSON.'}
        </p>
      </div>
      <div className="radar-ops-card">
        <span className="radar-ops-meta">03 / REAL ENVIRONMENT MONITORING</span>
        <h4>{locale === 'id' ? 'Sinyal Host Nyata, Tanpa Sensor Palsu' : 'Real Host Signals, Zero Fake Sensors'}</h4>
        <p>
          {locale === 'id'
            ? 'Otomatis aktif saat instalasi: antarmuka jaringan OS, kesehatan storage JSON, uptime proses Go, dan status kolektor. Mode live vs demo selalu transparan.'
            : 'Auto-enabled on setup: real OS network interfaces, JSON storage health, Go runtime uptime, and collector status. Live vs demo mode is always explicitly disclosed.'}
        </p>
      </div>
    </div>
  )
}
