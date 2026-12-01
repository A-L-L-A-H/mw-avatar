import type { MetadataRoute } from 'next'

export default function robots(): MetadataRoute.Robots {
  return {
    rules: {
      userAgent: '*',
      allow: '/',
      disallow: ['/api/', '/id/admin', '/en/admin'],
    },
    sitemap: 'https://avatar.net.id/sitemap.xml',
  }
}
