import { NextRequest, NextResponse } from 'next/server'

const locales = ['en', 'id'] as const

function preferredLocale(request: NextRequest) {
  const saved = request.cookies.get('avatar_locale')?.value
  if (saved === 'en' || saved === 'id') return saved
  const languages = request.headers.get('accept-language')?.toLowerCase() ?? ''
  return /(^|[,;\s])id([,-]|$)/.test(languages) ? 'id' : 'en'
}

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl
  const firstSegment = pathname.split('/')[1]
  const currentLocale = locales.find((locale) => locale === firstSegment)

  if (!currentLocale) {
    const url = request.nextUrl.clone()
    const locale = preferredLocale(request)
    url.pathname = `/${locale}${pathname === '/' ? '' : pathname}`
    return NextResponse.redirect(url)
  }

  const requestHeaders = new Headers(request.headers)
  requestHeaders.set('x-app-locale', currentLocale)
  return NextResponse.next({ request: { headers: requestHeaders } })
}

export const config = {
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico|opengraph-image|twitter-image|.*\\..*).*)'],
}
