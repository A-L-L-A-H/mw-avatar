import type { Metadata } from 'next'
import { notFound } from 'next/navigation'
import { AdminDashboard } from '@/components/admin/admin-shell'
import type { Locale } from '@/lib/i18n'

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>
}): Promise<Metadata> {
  const { locale: raw } = await params
  const locale = (raw === 'id' ? 'id' : 'en') as Locale
  return {
    title: locale === 'id' ? 'Admin — AVATAR Operations' : 'Admin — AVATAR Operations',
    description: 'Internal AVATAR inquiry triage and project management console.',
    robots: {
      index: false,
      follow: false,
    },
  }
}

export default async function AdminPage({
  params,
}: {
  params: Promise<{ locale: string }>
}) {
  const { locale: raw } = await params
  if (raw !== 'en' && raw !== 'id') notFound()
  return <AdminDashboard locale={raw as Locale} />
}
