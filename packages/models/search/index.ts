import { z } from 'zod'
import { Action } from '../audits'
import { Cohort } from '../people'

export const Range = z.enum(['week', 'previous', 'recent'])
export type Range = z.infer<typeof Range>

export const Lookback = z.enum(['day', 'week', 'month', 'quarter'])
export type Lookback = z.infer<typeof Lookback>

export const Compare = z.enum(['previous', 'year'])
export type Compare = z.infer<typeof Compare>

export const Span = z.enum(['recent', 'quarter', 'half'])
export type Span = z.infer<typeof Span>

export const RangeSearch = z.object({
  range: Range.default('week').catch('week'),
})

export const ReportSearch = z.object({
  range: Range.default('week').catch('week'),
  project: z.string().default('all').catch('all'),
  model: z.string().default('all').catch('all'),
  compare: Compare.default('previous').catch('previous'),
})

export const ScopeSearch = z.object({
  range: Range.default('week').catch('week'),
  namespace: z.string().default('').catch(''),
})

export const OverviewSearch = z.object({
  range: Range.default('week').catch('week'),
  namespace: z.string().default('').catch(''),
  account: z.string().default('all').catch('all'),
  compare: Compare.default('previous').catch('previous'),
})

export const SharesSearch = z.object({
  share: z.string().default('a').catch('a'),
})

export const PeopleSearch = z.object({
  range: Range.default('week').catch('week'),
  namespace: z.string().default('').catch(''),
  query: z.string().default('').catch(''),
})

export const ListsSearch = z.object({
  kind: Cohort.default('idle').catch('idle'),
  namespace: z.string().default('').catch(''),
})

export const MembersSearch = z.object({
  query: z.string().default('').catch(''),
  namespace: z.string().default('').catch(''),
})

export const TokensSearch = z.object({
  query: z.string().default('').catch(''),
  revoked: z.boolean().default(true).catch(true),
})

export const ConversationsSearch = z.object({
  query: z.string().default('').catch(''),
  period: Lookback.default('week').catch('week'),
  session: z.string().default('a').catch('a'),
})

export const AuditSearch = z.object({
  actor: z.string().default('').catch(''),
  action: z.union([z.literal('all'), Action]).default('all').catch('all'),
  period: Lookback.default('month').catch('month'),
})
