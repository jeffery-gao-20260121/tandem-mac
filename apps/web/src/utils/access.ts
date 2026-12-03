import type { Access, Me } from '@tandem/models/api'
import type { StaticDataRouteOption } from '@tanstack/vue-router'
import { holds } from '@tandem/common'

export function permits(me: Me, permissions: Access[], data: StaticDataRouteOption) {
  if (data.area === 'system') return me.admin && !me.organization
  if (data.area && !me.organization) return false
  return !data.access || holds(permissions, data.access)
}
