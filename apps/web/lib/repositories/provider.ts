'use client'

import {
  InMemoryOperationsAdapter,
  type DatabaseProviderName,
  type InquiryRepository,
  type OperationsDataProvider,
} from '@avatar/db'
import { FirebaseOperationsAdapter } from '@avatar/db/firebase'

let singletonProvider: OperationsDataProvider | null = null

export function getOperationsProvider(): OperationsDataProvider {
  if (singletonProvider) return singletonProvider
  const selected = (
    process.env.NEXT_PUBLIC_DB_PROVIDER ?? 'firebase'
  ).toLowerCase() as DatabaseProviderName
  if (selected === 'memory') {
    singletonProvider = new InMemoryOperationsAdapter()
  } else {
    singletonProvider = new FirebaseOperationsAdapter()
  }
  return singletonProvider
}

export function getInquiryRepository(): InquiryRepository {
  return getOperationsProvider().inquiries
}
