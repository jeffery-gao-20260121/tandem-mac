import type { QueryClient } from '@tanstack/vue-query'
import type { ParsedLocation } from '@tanstack/vue-router'
import { status } from '@tandem/queries'
import { getGetMeQueryOptions, getGetMyPermissionsQueryOptions } from '@tandem/queries/api'
import { redirect } from '@tanstack/vue-router'

export async function session(client: QueryClient, location: ParsedLocation) {
  try {
    const me = await client.ensureQueryData({ ...getGetMeQueryOptions(), revalidateIfStale: true })
    const access = me.organization ? await client.ensureQueryData({ ...getGetMyPermissionsQueryOptions(), revalidateIfStale: true }) : undefined
    return { me, permissions: access?.permissions ?? [] }
  } catch (error) {
    if (status(error) === 401) throw redirect({ to: '/login', search: { next: location.href } })
    throw error
  }
}
