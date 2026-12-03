import { z } from 'zod'
import {
  GetMyReportParams,
  getMyReportParamsRangeDefault,
  GetOrgListParams,
  GetOrgOverviewParams,
  Group,
  ListAuditsParams,
  listAuditsParamsDaysDefault,
  listAuditsParamsPageDefault,
  ListConversationsParams,
  ListMembersParams,
  ListProjectsParams,
  ListSettingsParams,
  listSettingsParamsNodeDefault,
  ListSystemAuditsParams,
  Role,
  Share,
} from '../api'

const text = z.string().default('').catch('')
const scope = GetOrgOverviewParams.shape.scope.unwrap().default('').catch('')
const project = GetOrgOverviewParams.shape.project.unwrap().or(z.literal('')).default('').catch('')
const range = GetMyReportParams.shape.range.catch(getMyReportParamsRangeDefault)
const period = ListConversationsParams.shape.period.default('week').catch('week')

export const NextSearch = z.object({
  next: z.string().regex(/^\/(?![/\\])/).default('/').catch('/'),
})

export const LoginSearch = NextSearch.extend({
  error: z.enum(['', 'failed', 'unverified', 'link']).default('').catch(''),
})

export const RangeSearch = z.object({ range })

export const SharesSearch = z.object({
  share: Share.shape.id.or(z.literal('')).default('').catch(''),
})

export const ScopeSearch = z.object({ scope, range })

export const ReportSearch = ScopeSearch.extend({ project })

export const RosterSearch = ReportSearch.extend({ query: text })

export const ListsSearch = z.object({
  scope,
  kind: GetOrgListParams.shape.kind.default('heavy').catch('heavy'),
})

export const UnitsSearch = z.object({ query: text })

export const UnitSearch = z.object({
  tab: z.enum(['members', 'bindings', 'settings', 'children', 'projects']).default('members').catch('members'),
})

export const ProjectsSearch = z.object({
  status: ListProjectsParams.shape.status.unwrap().or(z.literal('all')).default('active').catch('active'),
  query: text,
})

export const ProjectSearch = z.object({
  tab: z.enum(['overview', 'rules', 'settings', 'bindings']).default('overview').catch('overview'),
})

export const MembersSearch = z.object({
  unit: ListMembersParams.shape.unit.unwrap().or(z.literal('')).default('').catch(''),
  unassigned: ListMembersParams.shape.unassigned.unwrap().default(false).catch(false),
  status: ListMembersParams.shape.status.unwrap().or(z.literal('')).default('').catch(''),
  source: ListMembersParams.shape.source.unwrap().or(z.literal('')).default('').catch(''),
  query: text,
})

export const GroupsSearch = z.object({
  group: Group.shape.slug.default('').catch(''),
})

export const RolesSearch = z.object({
  role: Role.shape.slug.default('').catch(''),
})

export const BindingsSearch = z.object({ principal: text, role: text, scope: text })

export const SettingsSearch = z.object({
  node: ListSettingsParams.shape.node.catch(listSettingsParamsNodeDefault),
})

export const TokensSearch = z.object({
  query: text,
  revoked: z.boolean().default(false).catch(false),
})

export const ConversationsSearch = z.object({
  email: ListConversationsParams.shape.email.or(z.literal('')).default('').catch(''),
  period,
  session: text,
})

export const AuditSearch = z.object({
  actor: ListAuditsParams.shape.actor.unwrap().default('').catch(''),
  action: ListAuditsParams.shape.action.unwrap().or(z.literal('')).default('').catch(''),
  target: ListAuditsParams.shape.target.unwrap().default('').catch(''),
  days: ListAuditsParams.shape.days.catch(listAuditsParamsDaysDefault),
  page: ListAuditsParams.shape.page.catch(listAuditsParamsPageDefault),
})

export const SystemAuditSearch = AuditSearch.extend({
  organization: ListSystemAuditsParams.shape.organization.unwrap().or(z.literal('')).default('').catch(''),
})
