'use client'

import { useState } from 'react'
import { ShieldCheck, UserPlus } from 'lucide-react'
import {
  BOOTSTRAPPED_OWNER_EMAIL,
  canDeactivateAdmin,
  validateAdminProfileInput,
  type AdminActor,
  type AdminProfile,
  type AdminProfileUpsertInput,
} from '@avatar/db'
import type { Locale } from '@/lib/i18n'

interface TeamPanelProps {
  locale: Locale
  actor: AdminActor
  admins: AdminProfile[]
  loading: boolean
  onUpsertAdmin: (input: AdminProfileUpsertInput) => Promise<void>
  onToggleActive: (uid: string, active: boolean) => Promise<void>
}

export function TeamPanel({
  locale,
  actor,
  admins,
  loading,
  onUpsertAdmin,
  onToggleActive,
}: TeamPanelProps) {
  const isId = locale === 'id'
  const [uid, setUid] = useState('')
  const [email, setEmail] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [role, setRole] = useState<'admin' | 'owner'>('admin')
  const [saving, setSaving] = useState(false)
  const [togglingUid, setTogglingUid] = useState<string | null>(null)
  const [formError, setFormError] = useState<string | null>(null)

  async function handleAddAdmin(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setFormError(null)
    const checked = validateAdminProfileInput({
      uid,
      email,
      displayName,
      role,
      active: true,
    })
    if (!checked.ok) {
      setFormError(checked.error)
      return
    }
    setSaving(true)
    try {
      await onUpsertAdmin(checked.data)
      setUid('')
      setEmail('')
      setDisplayName('')
      setRole('admin')
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to save admin account.')
    } finally {
      setSaving(false)
    }
  }

  async function handleToggle(profile: AdminProfile) {
    setFormError(null)
    setTogglingUid(profile.uid)
    try {
      await onToggleActive(profile.uid, !profile.active)
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to update admin status.')
    } finally {
      setTogglingUid(null)
    }
  }

  return (
    <section className="admin-team-grid" aria-label={isId ? 'Manajemen Tim & Akses' : 'Team & RBAC Management'}>
      <div className="admin-panel-card">
        <div className="admin-panel-head">
          <div>
            <span className="mono-label">RBAC · /admins/{'{uid}'}</span>
            <h2>{isId ? 'Daftar Akun Admin Terdaftar' : 'Registered Admin Accounts'}</h2>
          </div>
          <span className="mono-label">
            {isId ? `AKTOR: ${actor.role.toUpperCase()}` : `ACTOR: ${actor.role.toUpperCase()}`}
          </span>
        </div>

        {loading && admins.length === 0 ? (
          <p className="admin-empty-copy">
            {isId ? 'Memuat daftar admin dari Firestore...' : 'Loading admin roster from Firestore...'}
          </p>
        ) : admins.length === 0 ? (
          <p className="admin-empty-copy">
            {isId
              ? 'Belum ada dokumen admin tambahan selain pemilik bootstrap.'
              : 'No additional admin documents found beyond the bootstrapped owner.'}
          </p>
        ) : (
          <div className="admin-team-list">
            {admins.map((member) => {
              const isBootstrappedOwner =
                member.email.trim().toLowerCase() === BOOTSTRAPPED_OWNER_EMAIL
              const canDisable = canDeactivateAdmin(member.email, false)
              return (
                <article key={member.uid} className="admin-team-row">
                  <div className="admin-team-meta">
                    <strong>{member.displayName}</strong>
                    <span className="admin-team-sub">
                      {member.email} · UID: <code>{member.uid}</code>
                    </span>
                    <span className="admin-team-role">
                      <ShieldCheck size={12} aria-hidden="true" />
                      {member.role.toUpperCase()} · {member.active ? (isId ? 'AKTIF' : 'ACTIVE') : isId ? 'NONAKTIF' : 'INACTIVE'}
                      {isBootstrappedOwner
                        ? isId
                          ? ' · PEMILIK BOOTSTRAP (ANTI-LOCKOUT)'
                          : ' · BOOTSTRAPPED OWNER (ANTI-LOCKOUT)'
                        : ''}
                    </span>
                  </div>
                  <div className="admin-team-actions">
                    <button
                      type="button"
                      className="admin-btn"
                      disabled={
                        togglingUid === member.uid ||
                        (member.active && !canDisable)
                      }
                      title={
                        member.active && !canDisable
                          ? isId
                            ? 'Pemilik bootstrap tidak dapat dinonaktifkan untuk mencegah lockout.'
                            : 'Bootstrapped owner cannot be deactivated to prevent lockout.'
                          : undefined
                      }
                      onClick={() => void handleToggle(member)}
                    >
                      {togglingUid === member.uid
                        ? isId
                          ? 'Menyimpan...'
                          : 'Updating...'
                        : member.active
                          ? isId
                            ? 'Nonaktifkan'
                            : 'Deactivate'
                          : isId
                            ? 'Aktifkan'
                            : 'Activate'}
                    </button>
                  </div>
                </article>
              )
            })}
          </div>
        )}
      </div>

      <div className="admin-panel-card">
        <div className="admin-panel-head">
          <div>
            <span className="mono-label">{isId ? 'OWNER ONLY · UPSERT' : 'OWNER ONLY · UPSERT'}</span>
            <h2>{isId ? 'Tambah / Perbarui Admin' : 'Add or Update Admin'}</h2>
          </div>
          <UserPlus size={16} aria-hidden="true" />
        </div>
        <p className="admin-empty-copy">
          {isId
            ? 'Masukkan Firebase Auth UID dan email Google anggota tim. Perubahan langsung berlaku pada aturan keamanan Firestore.'
            : 'Provide the team member Firebase Auth UID and Google email. Permissions take effect immediately under Firestore security rules.'}
        </p>

        <form className="admin-team-form" onSubmit={(e) => void handleAddAdmin(e)}>
          <label>
            Firebase Auth UID
            <input
              name="adminUid"
              value={uid}
              onChange={(e) => setUid(e.target.value)}
              placeholder="e.g. 9fK2mP7xQ1..."
              required
            />
          </label>
          <label>
            {isId ? 'Email Google' : 'Google Email'}
            <input
              type="email"
              name="adminEmail"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="engineer@avatar.net.id"
              required
            />
          </label>
          <label>
            {isId ? 'Nama Tampilan' : 'Display Name'}
            <input
              name="adminDisplayName"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              placeholder={isId ? 'Nama operator' : 'Operator name'}
              required
            />
          </label>
          <label>
            {isId ? 'Peran (Role)' : 'Role'}
            <select value={role} onChange={(e) => setRole(e.target.value as 'admin' | 'owner')}>
              <option value="admin">ADMIN</option>
              <option value="owner">OWNER</option>
            </select>
          </label>

          {formError ? (
            <p className="admin-alert" role="alert">
              {formError}
            </p>
          ) : null}

          <button type="submit" className="button button-dark" disabled={saving}>
            {saving
              ? isId
                ? 'Menyimpan...'
                : 'Saving...'
              : isId
                ? 'Simpan Akun Admin'
                : 'Save Admin Account'}
          </button>
        </form>
      </div>
    </section>
  )
}
