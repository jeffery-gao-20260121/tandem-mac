import type { Prefix } from '@tandem/models'

export const within = (path: string, prefix: Prefix) => prefix === '*' || path === prefix || path.startsWith(`${prefix}/`)
