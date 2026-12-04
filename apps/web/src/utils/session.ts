import type { QueryClient } from '@tanstack/vue-query'
import type { ParsedLocation } from '@tanstack/vue-router'
import { status } from '@tandem/queries'
import { getGetMeQueryOptions } from '@tandem/queries/api'
import { redirect } from '@tanstack/vue-router'

export async function session(client: QueryClient, location: ParsedLocation) {
  try {
    const me = await client.ensureQueryData({ ...getGetMeQueryOptions(), revalidateIfStale: true })
    return { me, permissions: me.permissions }
  } catch (error) {
    if (status(error) === 401) throw redirect({ to: '/login', search: { next: location.href } })
    throw error
  }
}
