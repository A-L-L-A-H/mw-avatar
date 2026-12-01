import { ImageResponse } from 'next/og'

export const alt = 'AVATAR — Agak Nakal, Kerja Kelar | A-L-L-A-H.COM X AVATAR.NET.ID'
export const size = { width: 1200, height: 630 }
export const contentType = 'image/png'

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div
        style={{
          width: '100%',
          height: '100%',
          backgroundColor: '#faf9f7',
          color: '#111214',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          borderTop: '14px solid #ce1126',
          padding: '44px 60px 42px',
          fontFamily: 'sans-serif',
        }}
      >
        {/* Top editorial hairline kicker */}
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            borderBottom: '1px solid rgba(17,18,20,0.18)',
            paddingBottom: '16px',
            fontSize: '18px',
            letterSpacing: '0.12em',
            color: '#4a4c52',
          }}
        >
          <span>WARUNG OPREK INDEPENDEN · 06°S</span>
          <span style={{ color: '#ce1126', fontWeight: 700 }}>MERAH · PERAK · WIB</span>
        </div>

        {/* Center composition: Bold typography + Two-Tone Merah Perak Split-A */}
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: '40px',
            marginTop: '12px',
          }}
        >
          <div style={{ display: 'flex', flexDirection: 'column', maxWidth: '720px' }}>
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '14px',
                fontSize: '24px',
                fontWeight: 700,
                letterSpacing: '0.1em',
                color: '#ce1126',
                marginBottom: '18px',
              }}
            >
              <span>AVATAR.</span>
              <span style={{ color: '#111214' }}>·</span>
              <span style={{ color: '#111214' }}>NAKAL DI GAYA · ADEM DI HATI</span>
            </div>
            <div
              style={{
                fontSize: '72px',
                fontWeight: 900,
                lineHeight: 0.92,
                letterSpacing: '-0.03em',
                display: 'flex',
                flexDirection: 'column',
              }}
            >
              <span>AGAK NAKAL,</span>
              <span style={{ color: '#ce1126' }}>KERJAAN KELAR.</span>
            </div>
            <div
              style={{
                marginTop: '22px',
                fontSize: '22px',
                lineHeight: 1.45,
                color: '#4a4c52',
              }}
            >
              Jaringan, server, software, automasi & RADAR — gaya santai, tangan bersih, hasil jalan terus.
            </div>
          </div>

          {/* Two-Tone Top Merah + Bottom Perak Kapur Split-A Plate */}
          <div
            style={{
              width: '248px',
              height: '248px',
              border: '2px solid #111214',
              background: 'linear-gradient(180deg, #ce1126 0%, #ce1126 50%, #e6e2d8 50%, #e6e2d8 100%)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              padding: '20px',
            }}
          >
            <svg width="190" height="190" viewBox="0 0 220 220" fill="none">
              <defs>
                <clipPath id="og-top">
                  <rect x="0" y="0" width="220" height="110" />
                </clipPath>
                <clipPath id="og-bottom">
                  <rect x="0" y="110" width="220" height="110" />
                </clipPath>
              </defs>
              <g clipPath="url(#og-top)">
                <path d="M36 186 L104 34 H136 L68 186 H36 Z" fill="#111214" />
                <path d="M114 34 H148 L194 186 H160 L114 34 Z" fill="#111214" />
              </g>
              <g clipPath="url(#og-bottom)">
                <path d="M36 186 L104 34 H136 L68 186 H36 Z" fill="#111214" />
                <path d="M114 34 H148 L194 186 H160 L114 34 Z" fill="#111214" />
              </g>
              <path d="M68 126 H166 V154 H56 L68 126 Z" fill="#CE1126" stroke="#111214" strokeWidth="4" />
              <rect x="172" y="176" width="12" height="12" fill="#CE1126" />
            </svg>
          </div>
        </div>

        {/* Bottom collab signature bar */}
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            borderTop: '1px solid rgba(17,18,20,0.18)',
            paddingTop: '18px',
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: '14px', fontSize: '26px', fontWeight: 900, letterSpacing: '0.08em' }}>
            <span>A-L-L-A-H.COM</span>
            <span
              style={{
                backgroundColor: '#ce1126',
                color: '#ffffff',
                padding: '2px 10px',
                fontSize: '20px',
                fontWeight: 900,
              }}
            >
              X
            </span>
            <span>AVATAR.NET.ID</span>
          </div>
          <span style={{ fontSize: '16px', letterSpacing: '0.1em', color: '#66686e' }}>
            22° SPLIT · KARYA RUMAH SENDIRI
          </span>
        </div>
      </div>
    ),
    { ...size },
  )
}
