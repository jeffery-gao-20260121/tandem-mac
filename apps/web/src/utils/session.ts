import type { QueryClient } from '@tanstack/vue-query'
import type { ParsedLocation } from '@tanstack/vue-router'
import { status } from '@tandem/queries'
import { getGetMeQueryOptions, getListMethodsQueryOptions } from '@tandem/queries/api'
import { redirect } from '@tanstack/vue-router'

export class Closed extends Error {}

const bindings = ['/authorize', '/device']

export async function oidc(client: QueryClient) {
  const { methods } = await client.ensureQueryData(getListMethodsQueryOptions())
  return methods.includes('oidc')
}

export async function session(client: QueryClient, location: ParsedLocation) {
  try {
    const me = await client.ensureQueryData({ ...getGetMeQueryOptions(), revalidateIfStale: true })
    return { me, permissions: me.permissions }
  } catch (error) {
    if (status(error) !== 401) throw error
    if (bindings.includes(location.pathname) && !(await oidc(client))) throw new Closed()
    throw redirect({ to: '/login', search: { next: location.href } })
  }
}
