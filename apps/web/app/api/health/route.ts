import { NextResponse } from 'next/server'
import { isCaloDaemonConfigured } from '@/lib/calo-daemon-bridge'
import { getCaloHealthSnapshot } from '@/lib/calo-server'
import { getInquiryWebhookDispatcher } from '@/lib/inquiry-webhook'
import { validateRadarDaemonUrl } from '@/lib/workshop-utils'

export const dynamic = 'force-dynamic'

export async function GET() {
  const calo = getCaloHealthSnapshot()
  const webhook = getInquiryWebhookDispatcher().getDiagnostics()
  const radarDaemonConfigured = Boolean(validateRadarDaemonUrl(process.env.RADAR_API_URL))
  const caloDaemonConfigured = isCaloDaemonConfigured()
  const eispDaemonConfigured = Boolean(validateRadarDaemonUrl(process.env.EISP_API_URL))

  return NextResponse.json(
    {
      status: 'ok',
      service: 'avatar-web-platform',
      timestamp: new Date().toISOString(),
      subsystems: {
        calo: {
          mode: caloDaemonConfigured ? 'go-daemon' : calo.mode,
          architecture: calo.architecture,
          streaming: calo.streaming,
          daemonConfigured: caloDaemonConfigured,
          limits: calo.limits,
          lanes: calo.lanes,
        },
        radar: {
          mode: radarDaemonConfigured ? 'live-daemon' : 'isolated-sandbox',
          daemonConfigured: radarDaemonConfigured,
        },
        eisp: {
          mode: eispDaemonConfigured ? 'live-daemon' : 'isolated-sandbox',
          daemonConfigured: eispDaemonConfigured,
        },
        inquiryWebhook: webhook,
      },
    },
    {
      status: 200,
      headers: {
        'Cache-Control': 'no-store, max-age=0',
      },
    },
  )
}
