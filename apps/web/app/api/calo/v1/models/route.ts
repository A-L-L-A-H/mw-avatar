import { NextResponse } from 'next/server'
import { CALO_ALIASES, CALO_MAX_PROMPT_CHARS } from '@/lib/calo-engine'
import { getActiveCaloMode } from '@/lib/calo-server'

export const dynamic = 'force-dynamic'

export async function GET() {
  const mode = getActiveCaloMode()
  return NextResponse.json(
    {
      object: 'list',
      data: CALO_ALIASES.map((alias) => ({
        id: alias.id,
        object: 'model',
        created: 1764547200,
        owned_by: 'avatar-calo',
        meta: {
          architecture: 'mixture-of-experts',
          streaming: true,
          max_prompt_chars: CALO_MAX_PROMPT_CHARS,
          title_id: alias.streetTitleId,
          title_en: alias.streetTitleEn,
          specialty_id: alias.moeSpecialtyId,
          specialty_en: alias.moeSpecialtyEn,
          expert_lane: alias.moeLaneId,
          fallback_lane: alias.moeFallbackLaneId,
        },
      })),
    },
    {
      headers: {
        'Cache-Control': 'no-store, max-age=0',
        'X-Calo-Mode': mode,
      },
    },
  )
}
