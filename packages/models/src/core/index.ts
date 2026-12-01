import { z } from 'zod'

export const Email = z.email()
export const Day = z.iso.date()
export const Time = z.iso.datetime({ offset: true })
export const Count = z.int().nonnegative()
export const Money = z.number().nonnegative().nullable()
export const Ratio = z.number().min(0).max(1)

export const Path = z.string().regex(/^[a-z0-9-]+(?:\/[a-z0-9-]+)*$/, '每段只能有小写字母、数字和连字符，用 / 分隔')
export type Path = z.infer<typeof Path>

export const Prefix = z.union([z.literal('*'), Path])
export type Prefix = z.infer<typeof Prefix>

export const Range = z.enum(['week', 'previous', 'recent'])
export type Range = z.infer<typeof Range>

export const Role = z.enum(['read', 'write', 'admin'])
export type Role = z.infer<typeof Role>

export const Account = z.enum(['none', 'team', 'api'])
export type Account = z.infer<typeof Account>

export const Status = z.enum(['active', 'idle', 'silent', 'pending', 'revoked', 'missing'])
export type Status = z.infer<typeof Status>

export const Tool = z.enum(['read', 'edit', 'shell', 'web', 'mcp', 'skill', 'agent', 'other'])
export type Tool = z.infer<typeof Tool>

export const Usage = z.object({
  sessions: Count,
  days: Count,
  turns: Count,
  tokens: Count,
  cost: Money,
})
export type Usage = z.infer<typeof Usage>

export const Item = z.object({
  name: z.string(),
  count: Count,
})
export type Item = z.infer<typeof Item>

export function page<T extends z.ZodType>(item: T) {
  return z.object({
    items: z.array(item),
    total: Count,
    page: z.int().min(1),
    size: z.int().min(1),
  })
}

export const Problem = z.object({
  error: z.object({
    code: z.string(),
    message: z.string(),
  }),
})
export type Problem = z.infer<typeof Problem>
