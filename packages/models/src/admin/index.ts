import { z } from 'zod'
import { Account, Count, Day, Email, Path, Prefix, Role, Time } from '../core'

export const Person = z.object({
  email: Email,
  name: z.string().trim().min(1, '请填写姓名'),
  namespace: Path,
  manager: Email.nullable(),
  timezone: z.string().min(1, '请选择时区'),
  account: Account,
  active: z.boolean(),
})
export type Person = z.infer<typeof Person>

export const Namespace = z.object({
  path: Path,
  name: z.string().trim().min(1, '请填写显示名'),
})
export type Namespace = z.infer<typeof Namespace>

export const Branch = Namespace.extend({
  people: Count,
  children: Count,
  grants: Count,
  policies: Count,
})
export type Branch = z.infer<typeof Branch>

export const Principal = z.string().regex(/^(?:user:[^\s@]+@[^\s@]+|namespace:[a-z0-9-]+(?:\/[a-z0-9-]+)*)$/, '写成 user:邮箱 或 namespace:路径')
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

export const Policy = z.discriminatedUnion('key', [
  z.object({ key: z.literal('content_upload'), value: z.boolean() }),
  z.object({ key: z.literal('capture_images'), value: z.boolean() }),
  z.object({ key: z.literal('max_chars'), value: z.int().min(1_000, '不能小于 1,000').max(200_000, '不能超过 200,000') }),
  z.object({ key: z.literal('min_plugin_version'), value: z.string().regex(/^\d+\.\d+\.\d+$/, '格式应为 x.y.z') }),
  z.object({ key: z.literal('report_timezone'), value: z.string().min(1, '请选择时区') }),
  z.object({ key: z.literal('heavy_user_ratio'), value: z.number().gt(0, '要大于 0').max(0.5, '不能超过 0.5') }),
  z.object({ key: z.literal('low_usage_turns'), value: z.int().min(1, '至少为 1').max(100, '不能超过 100') }),
])
export type Policy = z.infer<typeof Policy>

export const Effective = Policy.and(z.object({ source: Prefix }))
export type Effective = z.infer<typeof Effective>

export const Price = z.object({
  model: z.string().trim().min(1, '请填写模型'),
  effective: Day,
  input: z.number().nonnegative(),
  output: z.number().nonnegative(),
  cacheRead: z.number().nonnegative(),
  cacheWrite5m: z.number().nonnegative(),
  cacheWrite1h: z.number().nonnegative(),
})
export type Price = z.infer<typeof Price>

export const Unpriced = z.object({
  model: z.string(),
  turns: Count,
  first: Time,
})
export type Unpriced = z.infer<typeof Unpriced>

export const Pricing = z.object({
  prices: z.array(Price),
  unpriced: z.array(Unpriced),
})
export type Pricing = z.infer<typeof Pricing>

export const Period = z
  .object({ from: Day, to: Day })
  .refine((v) => v.from <= v.to, { message: '开始日期不能晚于结束日期', path: ['to'] })
export type Period = z.infer<typeof Period>

export const Mode = z.enum(['merge', 'replace'])
export type Mode = z.infer<typeof Mode>

export const Import = z.object({
  mode: Mode,
  csv: z.string().min(1, '请选择 CSV 文件'),
})
export type Import = z.infer<typeof Import>

export const Preview = z.object({
  mode: Mode,
  added: z.array(Person),
  updated: z.array(z.object({ email: Email, fields: z.array(z.string()) })),
  removed: z.array(z.object({ email: Email, name: z.string() })),
  errors: z.array(z.object({ line: z.int().min(1), message: z.string() })),
})
export type Preview = z.infer<typeof Preview>

export const Outcome = z.object({
  added: Count,
  updated: Count,
  removed: Count,
})
export type Outcome = z.infer<typeof Outcome>

export const Decision = z.object({
  id: z.uuid(),
  status: z.enum(['done', 'rejected']),
  note: z.string().trim().nullable(),
})
export type Decision = z.infer<typeof Decision>

export const Silence = z.object({
  email: Email,
  name: z.string(),
  namespace: Path,
  seen: Time,
  days: Count,
  hints: z.array(z.string().length(4)),
})
export type Silence = z.infer<typeof Silence>

export const Action = z.enum([
  'namespace',
  'import',
  'update',
  'grant',
  'issue',
  'revoke',
  'configure',
  'price',
  'recompute',
  'delete',
  'view',
  'export',
  'job',
])
export type Action = z.infer<typeof Action>

export const Audit = z.object({
  id: z.int().positive(),
  at: Time,
  actor: z.string(),
  action: Action,
  target: z.string().nullable(),
  detail: z.record(z.string(), z.unknown()).nullable(),
})
export type Audit = z.infer<typeof Audit>

export const Filter = z.object({
  actor: z.string().optional(),
  action: Action.optional(),
  from: Day.optional(),
  to: Day.optional(),
})
export type Filter = z.infer<typeof Filter>
