import { z } from 'zod'
import {
  Assignment,
  Audit,
  Branch,
  Decision,
  Effective,
  Filter,
  Grant,
  Import,
  Outcome,
  Period,
  Person,
  Policy,
  Preview,
  Price,
  Pricing,
  Principal,
  Namespace,
  Silence,
} from '../admin'
import { Conversation, Transcript } from '../conversation'
import { Count, Email, Path, Prefix, Range } from '../core'
import { Code, Deletion, Device, Plugin } from '../device'
import { Cohort, Entry, Export, Member, Overview, Rollup, View } from '../org'
import { Report, Sessions, Tops, Trend } from '../report'
import { Lookback } from '../search'
import { Share } from '../share'
import { User } from '../user'

export interface Endpoint {
  method: 'GET' | 'POST' | 'PUT' | 'DELETE'
  path: string
  input: z.ZodType
  output: z.ZodType
}

const none = z.void()
const range = z.object({ range: Range })
const id = z.object({ id: z.uuid() })
const scope = z.object({ namespace: Prefix })
const key = z.object({ namespace: Prefix, key: z.enum(Policy.options.map((option) => option.shape.key.value)) })

export const api = {
  'auth.logout': { method: 'POST', path: '/api/auth/logout', input: none, output: z.void() },

  'me.user': { method: 'GET', path: '/api/me', input: none, output: User },
  'me.report': { method: 'GET', path: '/api/me/report', input: range, output: Report },
  'me.sessions': {
    method: 'GET',
    path: '/api/me/sessions',
    input: z.object({ range: Range, page: z.int().min(1) }),
    output: Sessions,
  },
  'me.code': { method: 'POST', path: '/api/me/install-code', input: none, output: Code },
  'me.devices': { method: 'GET', path: '/api/me/devices', input: none, output: z.array(Device) },
  'me.revoke': { method: 'POST', path: '/api/me/devices/:id/revoke', input: id, output: Device },
  'me.plugin': { method: 'GET', path: '/api/me/plugin', input: none, output: Plugin },
  'me.erase': { method: 'POST', path: '/api/me/deletion-request', input: none, output: Deletion },
  'me.shares': { method: 'GET', path: '/api/me/shares', input: none, output: z.array(Share) },
  'me.share': { method: 'GET', path: '/api/me/shares/:id', input: id, output: Share },

  'org.overview': { method: 'GET', path: '/api/org/summary', input: scope, output: Overview },
  'org.trend': { method: 'GET', path: '/api/org/trend', input: scope.extend({ weeks: z.int().min(1).max(26) }), output: Trend },
  'org.top': { method: 'GET', path: '/api/org/top', input: scope, output: Tops },
  'org.members': { method: 'GET', path: '/api/org/people', input: scope.extend({ range: Range }), output: z.array(Member) },
  'org.report': {
    method: 'GET',
    path: '/api/org/people/:email',
    input: z.object({ email: z.email(), range: Range }),
    output: Report,
  },
  'org.breakdown': { method: 'GET', path: '/api/org/breakdown', input: scope.extend({ range: Range }), output: z.array(Rollup) },
  'org.cohort': { method: 'GET', path: '/api/org/lists', input: scope.extend({ kind: Cohort }), output: z.array(Entry) },
  'org.export': {
    method: 'GET',
    path: '/api/org/export',
    input: scope.extend({ view: View, range: Range.optional() }),
    output: Export,
  },

  'admin.namespaces': { method: 'GET', path: '/api/admin/namespaces', input: none, output: z.array(Branch) },
  'admin.namespace': { method: 'PUT', path: '/api/admin/namespaces/:namespace', input: z.object({ namespace: Path, name: Namespace.shape.name }), output: Namespace },
  'admin.dissolve': { method: 'DELETE', path: '/api/admin/namespaces/:namespace', input: z.object({ namespace: Path }), output: z.void() },
  'admin.grants': { method: 'GET', path: '/api/admin/namespaces/:namespace/grants', input: scope, output: z.array(Assignment) },
  'admin.grant': { method: 'PUT', path: '/api/admin/namespaces/:namespace/grants/:principal', input: scope.extend({ principal: Principal, role: Grant.shape.role }), output: Grant },
  'admin.withdraw': { method: 'DELETE', path: '/api/admin/namespaces/:namespace/grants/:principal', input: scope.extend({ principal: Principal }), output: z.void() },
  'admin.policies': { method: 'GET', path: '/api/admin/namespaces/:namespace/policies', input: scope, output: z.array(Effective) },
  'admin.policy': { method: 'PUT', path: '/api/admin/namespaces/:namespace/policies/:key', input: Policy.and(scope), output: Effective },
  'admin.inherit': { method: 'DELETE', path: '/api/admin/namespaces/:namespace/policies/:key', input: key, output: Effective },
  'admin.people': { method: 'GET', path: '/api/admin/people', input: none, output: z.array(Person) },
  'admin.person': { method: 'PUT', path: '/api/admin/people/:email', input: Person, output: Person },
  'admin.preview': { method: 'POST', path: '/api/admin/people/import/preview', input: Import, output: Preview },
  'admin.import': { method: 'POST', path: '/api/admin/people/import', input: Import, output: Outcome },
  'admin.tokens': { method: 'GET', path: '/api/admin/tokens', input: none, output: z.array(Device) },
  'admin.revoke': { method: 'POST', path: '/api/admin/tokens/:id/revoke', input: id, output: Device },
  'admin.pricing': { method: 'GET', path: '/api/admin/prices', input: none, output: Pricing },
  'admin.price': { method: 'PUT', path: '/api/admin/prices', input: Price, output: Price },
  'admin.recompute': { method: 'POST', path: '/api/admin/prices/recompute', input: Period, output: z.object({ turns: Count }) },
  'admin.deletions': { method: 'GET', path: '/api/admin/deletions', input: none, output: z.array(Deletion) },
  'admin.decide': { method: 'POST', path: '/api/admin/deletions/:id', input: Decision, output: Deletion },
  'admin.conversations': {
    method: 'GET',
    path: '/api/admin/conversations',
    input: z.object({ email: Email, period: Lookback }),
    output: z.array(Conversation),
  },
  'admin.conversation': {
    method: 'GET',
    path: '/api/admin/conversations/:session',
    input: z.object({ session: z.string().min(1) }),
    output: Transcript,
  },
  'admin.thinking': {
    method: 'GET',
    path: '/api/admin/conversations/:session/turns/:turn/thinking',
    input: z.object({ session: z.string().min(1), turn: z.int().min(1) }),
    output: z.array(z.string()),
  },
  'admin.silence': { method: 'GET', path: '/api/admin/silence', input: none, output: z.array(Silence) },
  'admin.audit': { method: 'GET', path: '/api/admin/audit', input: Filter, output: z.array(Audit) },
} as const satisfies Record<string, Endpoint>

export type Api = typeof api
export type Key = keyof Api
export type Input<K extends Key> = z.input<Api[K]['input']>
export type Output<K extends Key> = z.output<Api[K]['output']>
