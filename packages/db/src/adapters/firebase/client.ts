'use client'

import { initializeApp, getApps, getApp, type FirebaseApp, type FirebaseOptions } from 'firebase/app'
import {
  getAuth,
  GoogleAuthProvider,
  signInWithPopup,
  signOut,
  onAuthStateChanged,
  type Auth,
  type User,
} from 'firebase/auth'
import {
  getFirestore,
  doc,
  getDoc,
  getDocFromServer,
  type Firestore,
} from 'firebase/firestore'
import { FIRESTORE_COLLECTIONS } from './mappers'

export interface FirebaseAdapterConfig extends FirebaseOptions {
  firestoreDatabaseId?: string
}

export enum OperationType {
  CREATE = 'create',
  UPDATE = 'update',
  DELETE = 'delete',
  LIST = 'list',
  GET = 'get',
  WRITE = 'write',
}

export interface FirestoreErrorInfo {
  error: string
  operationType: OperationType
  path: string | null
  authInfo: {
    userId?: string | null
    email?: string | null
    emailVerified?: boolean | null
    isAnonymous?: boolean | null
    tenantId?: string | null
    providerInfo?: {
      providerId?: string | null
      email?: string | null
    }[]
  }
}

const BOOTSTRAPPED_OWNER_EMAIL = 'mohammedrezzafahlevi@gmail.com'

// No default config. Callers must pass explicit Firebase config via
// configureFirebaseAdapter(); this keeps local tests and CI independent of
// private/ignored config files.
let activeConfig: FirebaseAdapterConfig = {}
let cachedApp: FirebaseApp | null = null
let cachedDb: Firestore | null = null
let cachedAuth: Auth | null = null
let connectionChecked = false

export function configureFirebaseAdapter(config: FirebaseAdapterConfig): void {
  activeConfig = config
  cachedApp = null
  cachedDb = null
  cachedAuth = null
  connectionChecked = false
}

export function getFirebaseApp(): FirebaseApp {
  if (!cachedApp) {
    cachedApp = getApps().length > 0 ? getApp() : initializeApp(activeConfig)
  }
  return cachedApp
}

export function getFirebaseAuth(): Auth {
  if (!cachedAuth) {
    cachedAuth = getAuth(getFirebaseApp())
  }
  return cachedAuth
}

export function getFirebaseDb(): Firestore {
  if (!cachedDb) {
    const app = getFirebaseApp()
    cachedDb = activeConfig.firestoreDatabaseId
      ? getFirestore(app, activeConfig.firestoreDatabaseId)
      : getFirestore(app)
  }
  return cachedDb
}

export function handleFirestoreError(
  error: unknown,
  operationType: OperationType,
  path: string | null,
): never {
  const auth = getFirebaseAuth()
  const errInfo: FirestoreErrorInfo = {
    error: error instanceof Error ? error.message : String(error),
    authInfo: {
      userId: auth.currentUser?.uid,
      email: auth.currentUser?.email,
      emailVerified: auth.currentUser?.emailVerified,
      isAnonymous: auth.currentUser?.isAnonymous,
      tenantId: auth.currentUser?.tenantId,
      providerInfo:
        auth.currentUser?.providerData?.map((provider) => ({
          providerId: provider.providerId,
          email: provider.email,
        })) || [],
    },
    operationType,
    path,
  }
  console.error('Firestore Error: ', JSON.stringify(errInfo))
  throw new Error(JSON.stringify(errInfo))
}

export async function testFirestoreConnection(): Promise<boolean> {
  if (connectionChecked) return true
  connectionChecked = true
  try {
    await getDocFromServer(doc(getFirebaseDb(), 'test', 'connection'))
    return true
  } catch (error) {
    if (error instanceof Error && error.message.includes('the client is offline')) {
      console.error('Please check your Firebase configuration.')
      return false
    }
    // Permission denied on /test/connection still proves live connectivity to Firestore.
    return true
  }
}

export async function signInWithGoogleAdmin(): Promise<User> {
  const auth = getFirebaseAuth()
  const provider = new GoogleAuthProvider()
  provider.setCustomParameters({ prompt: 'select_account' })
  const credential = await signInWithPopup(auth, provider)
  return credential.user
}

export async function signOutAdmin(): Promise<void> {
  await signOut(getFirebaseAuth())
}

export function subscribeAdminAuth(callback: (user: User | null) => void): () => void {
  return onAuthStateChanged(getFirebaseAuth(), callback)
}

export async function verifyAdminRole(user: User): Promise<{
  isAdmin: boolean
  role: 'owner' | 'admin' | null
}> {
  if (!user.email || !user.emailVerified) {
    return { isAdmin: false, role: null }
  }
  if (user.email.toLowerCase() === BOOTSTRAPPED_OWNER_EMAIL) {
    return { isAdmin: true, role: 'owner' }
  }
  try {
    const snap = await getDoc(doc(getFirebaseDb(), FIRESTORE_COLLECTIONS.admins, user.uid))
    if (!snap.exists()) {
      return { isAdmin: false, role: null }
    }
    const data = snap.data() as { active?: boolean; role?: 'owner' | 'admin' }
    if (data.active === true) {
      return { isAdmin: true, role: data.role === 'owner' ? 'owner' : 'admin' }
    }
    return { isAdmin: false, role: null }
  } catch {
    return { isAdmin: false, role: null }
  }
}
