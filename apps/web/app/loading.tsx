import { AvatarSplitSpinner } from '@/components/brand/avatar-motion'

export default function GlobalLoadingState() {
  return (
    <main id="main-content" className="route-loading-stage" aria-busy="true">
      <div className="route-loading-inner">
        <AvatarSplitSpinner size={28} label="Loading AVATAR workshop view" />
        <span className="mono-label">AVATAR · 06°S · LOADING WORKSPACE</span>
      </div>
    </main>
  )
}
