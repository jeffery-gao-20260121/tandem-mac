import type { Access, Me } from '@tandem/models/api'
import type { StaticDataRouteOption } from '@tanstack/vue-router'
import { holds, parse, scopes } from '@tandem/common'

export function permits(me: Me, permissions: Access[], data: StaticDataRouteOption) {
  if (data.area === 'system') return me.admin && !me.organization
  if (data.area && !me.organization) return false
  return !data.access || holds(permissions, data.access)
}

const kinds = ['organization', 'unit', 'project']

export const nodes = (permissions: Access[], permission: string) =>
  scopes(permissions, permission)
    .filter((scope) => kinds.includes(parse(scope).type) && (scope === 'organization' || parse(scope).value !== ''))
    .sort((a, b) => kinds.indexOf(parse(a).type) - kinds.indexOf(parse(b).type) || a.localeCompare(b))
