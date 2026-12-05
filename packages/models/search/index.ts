import { z } from 'zod'
import {
  GetMyReportParams,
  getMyReportParamsRangeDefault,
  GetOrgListParams,
  GetOrgOverviewParams,
  GetSystemOverviewParams,
  getSystemOverviewParamsDaysDefault,
  Group,
  ListAuditsParams,
  listAuditsParamsDaysDefault,
  ListConversationsParams,
  listConversationsParamsDaysDefault,
  ListSettingsParams,
  listSettingsParamsNodeDefault,
  Role,
  Share,
} from '../api'

const text = z.string().default('').catch('')
const scope = GetOrgOverviewParams.shape.scope.unwrap().default('').catch('')
const project = GetOrgOverviewParams.shape.project.unwrap().or(z.literal('')).default('').catch('')
const range = GetMyReportParams.shape.range.catch(getMyReportParamsRangeDefault)

export const NextSearch = z.object({
  next: z.string().regex(/^\/(?![/\\])/).default('/').catch('/'),
})

export const LoginSearch = NextSearch.extend({
  error: z.enum(['', 'failed', 'unverified', 'link']).default('').catch(''),
})

export const RangeSearch = z.object({ range })

export const SharesSearch = z.object({
  share: Share.shape.id.or(z.literal('')).default('').catch(''),
  filter: z.enum(['all', 'unread']).default('all').catch('all'),
})

export const ScopeSearch = z.object({ scope, range })

export const ReportSearch = ScopeSearch.extend({ project })

export const ListsSearch = z.object({
  scope,
  kind: GetOrgListParams.shape.kind.default('heavy').catch('heavy'),
})

export const UnitsSearch = z.object({ query: text })

export const UnitSearch = z.object({
  tab: z.enum(['members', 'bindings', 'settings', 'children', 'projects']).default('members').catch('members'),
})

export const ProjectsSearch = z.object({
  status: z.enum(['active', 'archived', 'all']).default('active').catch('active'),
})

export const ProjectSearch = z.object({
  tab: z.enum(['overview', 'rules', 'settings', 'bindings']).default('overview').catch('overview'),
})

export const MembersSearch = z.object({
  unit: text,
  unassigned: z.boolean().default(false).catch(false),
  status: z.enum(['active', 'inactive']).or(z.literal('')).default('').catch(''),
})

export const GroupsSearch = z.object({
  group: Group.shape.slug.default('').catch(''),
})

export const RolesSearch = z.object({
  role: Role.shape.slug.default('').catch(''),
})

export const SettingsSearch = z.object({
  node: ListSettingsParams.shape.node.catch(listSettingsParamsNodeDefault),
})

export const ConversationsSearch = z.object({
  member: z.uuid().or(z.literal('')).default('').catch(''),
  days: ListConversationsParams.shape.days.catch(listConversationsParamsDaysDefault),
  session: text,
})

export const AuditSearch = z.object({
  days: ListAuditsParams.shape.days.catch(listAuditsParamsDaysDefault),
})

export const PlatformSearch = z.object({
  days: GetSystemOverviewParams.shape.days.catch(getSystemOverviewParamsDaysDefault),
})

export const OrganizationsSearch = PlatformSearch.extend({
  status: z.enum(['all', 'active', 'inactive']).default('all').catch('all'),
})

export const SystemAuditSearch = AuditSearch.extend({
  organization: text,
})

export const AuthorizeSearch = z.object({
  client_id: z.string().default('').catch(''),
  redirect_uri: z.string().default('').catch(''),
  code_challenge: z.string().default('').catch(''),
  code_challenge_method: z.string().default('').catch(''),
  state: z.string().default('').catch(''),
})

export const DeviceSearch = z.object({
  user_code: z.string().max(32).default('').catch(''),
})
