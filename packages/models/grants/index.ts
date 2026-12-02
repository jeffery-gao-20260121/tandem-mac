import { z } from 'zod'
import { Prefix } from '../namespaces'

export const Role = z.enum(['read', 'write', 'admin'])
export type Role = z.infer<typeof Role>

export const Principal = z.string().regex(/^(?:user:[^\s@]+@[^\s@]+|namespace:[a-z0-9-]+(?:\/[a-z0-9-]+)*)$/, 'Use user:<email> or namespace:<path>')
export type Principal = z.infer<typeof Principal>

export const Grant = z.object({
  prefix: Prefix,
  principal: Principal,
  role: Role,
})
export type Grant = z.infer<typeof Grant>

export const Relation = z.enum(['self', 'ancestor', 'descendant'])
export type Relation = z.infer<typeof Relation>

export const Assignment = Grant.extend({ relation: Relation })
export type Assignment = z.infer<typeof Assignment>
