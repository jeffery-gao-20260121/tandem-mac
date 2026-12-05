import type { GetOrgListParams, GetOrgOverviewParams, GetSystemOverviewParams } from '@tandem/models/api'
import {
  getGetOrgListQueryKey,
  getGetOrgListUrl,
  getListOrgMembersQueryKey,
  getListOrgMembersUrl,
  getListSystemExclusionsQueryKey,
  getListSystemExclusionsUrl,
  getListSystemOrganizationsQueryKey,
  getListSystemOrganizationsUrl,
  getOrgList,
  listOrgMembers,
  listSystemExclusions,
  listSystemOrganizations,
} from '@tandem/queries/api'

type Range = NonNullable<GetOrgOverviewParams['range']>
type Days = NonNullable<GetSystemOverviewParams['days']>

const states = { all: undefined, active: ['true' as const], inactive: ['false' as const] }

export const roster = (search: { scope: string; project: string; range: Range }) => ({
  fetch: listOrgMembers,
  key: getListOrgMembersQueryKey,
  url: getListOrgMembersUrl,
  params: { scope: search.scope || undefined, project: search.project || undefined, range: search.range },
  sort: [{ id: 'turns', desc: true }],
})

export const cohort = (search: { scope: string; kind: GetOrgListParams['kind'] }) => ({
  fetch: getOrgList,
  key: getGetOrgListQueryKey,
  url: getGetOrgListUrl,
  params: { scope: search.scope || undefined, kind: search.kind },
  sort: [{ id: 'turns', desc: search.kind === 'heavy' }],
})

export const directory = (search: { days: Days; status: keyof typeof states }) => ({
  fetch: listSystemOrganizations,
  key: getListSystemOrganizationsQueryKey,
  url: getListSystemOrganizationsUrl,
  params: { days: search.days, active: states[search.status] },
  sort: [{ id: 'turns', desc: true }],
})

export const exclusions = {
  fetch: listSystemExclusions,
  key: getListSystemExclusionsQueryKey,
  url: getListSystemExclusionsUrl,
  sort: [{ id: 'created_at', desc: true }],
}
