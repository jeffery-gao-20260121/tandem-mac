import type { Grant, Prefix, Role } from '@tandem/models'

const rank: Record<Role, number> = { read: 0, write: 1, admin: 2 }

export const within = (path: string, prefix: Prefix) => prefix === '*' || path === prefix || path.startsWith(`${prefix}/`)

export const can = (grants: Grant[], need: Role, path?: string) =>
  grants.some((grant) => rank[grant.role] >= rank[need] && (path === undefined || within(path, grant.prefix)))
