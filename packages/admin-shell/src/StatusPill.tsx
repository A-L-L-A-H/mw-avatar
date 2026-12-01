import { AvatarStatusLabel, type StatusTone } from '@avatar/ui'

export function StatusPill({ label, tone = 'neutral' }: { label: string; tone?: StatusTone }) {
  return <AvatarStatusLabel label={label} tone={tone} />
}
