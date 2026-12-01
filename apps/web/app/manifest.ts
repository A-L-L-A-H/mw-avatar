import type { MetadataRoute } from 'next'

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: 'AVATAR — Independent Systems Workshop',
    short_name: 'AVATAR',
    description:
      'Agak nakal di gaya, niat lurus di kode. Networks, private servers, RADAR, E-ISP portable billing, and CALO public MoE AI.',
    start_url: '/id',
    display: 'standalone',
    background_color: '#faf9f7',
    theme_color: '#111214',
    icons: [
      {
        src: '/brand/favicon.svg',
        sizes: 'any',
        type: 'image/svg+xml',
      },
      {
        src: '/brand/pack/app-icon-avatar-192.png',
        sizes: '192x192',
        type: 'image/png',
      },
      {
        src: '/brand/pack/app-icon-avatar-512.png',
        sizes: '512x512',
        type: 'image/png',
      },
      {
        src: '/apple-icon.png',
        sizes: '180x180',
        type: 'image/png',
      },
    ],
  }
}
