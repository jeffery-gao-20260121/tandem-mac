import type { AnyRoute } from '@tanstack/vue-router'
import type { Component, MaybeRefOrGetter } from 'vue'
import {
  BadgeDollarSign,
  BellOff,
  Building2,
  Contact,
  FolderKanban,
  FolderSync,
  Handshake,
  House,
  Inbox,
  KeyRound,
  KeySquare,
  LayoutDashboard,
  LayoutGrid,
  ListChecks,
  MessagesSquare,
  Network,
  Plug,
  ScrollText,
  ServerCog,
  ShieldCheck,
  ShieldOff,
  ShieldUser,
  SlidersHorizontal,
  Trash2,
  Users,
  UsersRound,
} from '@lucide/vue'
import { useAccess } from '@tandem/composables'
import { useGetMe, useListReportScopes } from '@tandem/queries/api'
import { linkOptions, useMatches, useRouter } from '@tanstack/vue-router'
import { computed, onScopeDispose, shallowRef, toValue } from 'vue'
import { useI18n } from 'vue-i18n'
import { permits } from '../../../utils'
import { useNotices } from './notices'

const loose = { includeSearch: false }

const pages = {
  report: { label: 'shell.pages.me.report', icon: House, link: linkOptions({ to: '/me', activeOptions: { exact: true, includeSearch: false } }) },
  plugin: { label: 'shell.pages.me.plugin', icon: Plug, link: linkOptions({ to: '/me/plugin' }) },
  credentials: { label: 'shell.pages.me.keys', icon: KeySquare, link: linkOptions({ to: '/me/keys' }) },
  shares: { label: 'shell.pages.me.shares', icon: Inbox, link: linkOptions({ to: '/me/shares', activeOptions: loose }) },
  overview: { label: 'shell.pages.org.overview', icon: LayoutDashboard, link: linkOptions({ to: '/org', activeOptions: { exact: true, includeSearch: false } }) },
  activity: { label: 'shell.pages.org.members', icon: Users, link: linkOptions({ to: '/org/members', activeOptions: loose }) },
  breakdown: { label: 'shell.pages.org.units', icon: Network, link: linkOptions({ to: '/org/units', activeOptions: loose }) },
  spending: { label: 'shell.pages.org.projects', icon: FolderKanban, link: linkOptions({ to: '/org/projects', activeOptions: loose }) },
  lists: { label: 'shell.pages.org.lists', icon: ListChecks, link: linkOptions({ to: '/org/lists', activeOptions: loose }) },
  units: { label: 'shell.pages.admin.units', icon: Network, link: linkOptions({ to: '/admin/units', activeOptions: loose }) },
  projects: { label: 'shell.pages.admin.projects', icon: FolderKanban, link: linkOptions({ to: '/admin/projects', activeOptions: loose }) },
  members: { label: 'shell.pages.admin.members', icon: Contact, link: linkOptions({ to: '/admin/members', activeOptions: loose }) },
  groups: { label: 'shell.pages.admin.groups', icon: UsersRound, link: linkOptions({ to: '/admin/groups', activeOptions: loose }) },
  roles: { label: 'shell.pages.admin.roles', icon: ShieldUser, link: linkOptions({ to: '/admin/roles', activeOptions: loose }) },
  bindings: { label: 'shell.pages.admin.bindings', icon: Handshake, link: linkOptions({ to: '/admin/bindings', activeOptions: loose }) },
  settings: { label: 'shell.pages.admin.settings', icon: SlidersHorizontal, link: linkOptions({ to: '/admin/settings', activeOptions: loose }) },
  audit: { label: 'shell.pages.admin.audit', icon: ScrollText, link: linkOptions({ to: '/admin/audit', activeOptions: loose }) },
  keys: { label: 'shell.pages.admin.keys', icon: KeySquare, link: linkOptions({ to: '/admin/keys' }) },
  scim: { label: 'shell.pages.admin.scim', icon: FolderSync, link: linkOptions({ to: '/admin/scim' }) },
  tokens: { label: 'shell.pages.admin.tokens', icon: KeyRound, link: linkOptions({ to: '/admin/tokens', activeOptions: loose }) },
  deletions: { label: 'shell.pages.admin.deletions', icon: Trash2, link: linkOptions({ to: '/admin/deletions' }) },
  silence: { label: 'shell.pages.admin.silence', icon: BellOff, link: linkOptions({ to: '/admin/silence' }) },
  conversations: { label: 'shell.pages.admin.conversations', icon: MessagesSquare, link: linkOptions({ to: '/admin/conversations', activeOptions: loose }) },
  platform: { label: 'shell.pages.system.overview', icon: LayoutDashboard, link: linkOptions({ to: '/system', activeOptions: { exact: true, includeSearch: false } }) },
  organizations: { label: 'shell.pages.system.organizations', icon: Building2, link: linkOptions({ to: '/system/organizations' }) },
  issuers: { label: 'shell.pages.system.keys', icon: KeySquare, link: linkOptions({ to: '/system/keys' }) },
  prices: { label: 'shell.pages.system.prices', icon: BadgeDollarSign, link: linkOptions({ to: '/system/prices' }) },
  exclusions: { label: 'shell.pages.system.exclusions', icon: ShieldOff, link: linkOptions({ to: '/system/exclusions' }) },
  records: { label: 'shell.pages.system.audit', icon: ScrollText, link: linkOptions({ to: '/system/audit', activeOptions: loose }) },
}

const actions = [{ label: 'shell.actions.link', icon: Plug, link: linkOptions({ to: '/me/plugin' }) }]

const branch = (path: string) => linkOptions({ to: '/org/members', search: { scope: `unit:${path}` } })

interface Page {
  label: string
  title?: string
  icon: Component
  link: ReturnType<typeof branch> | (typeof pages)[keyof typeof pages]['link']
}

const lineage = (route: AnyRoute | undefined): AnyRoute[] => (route ? [...lineage(route.parentRoute), route] : [])

function useVisibility() {
  const router = useRouter()
  const { data: me } = useGetMe()
  return computed(() => {
    const viewer = me.value
    const permissions = viewer?.permissions ?? []
    return (page: Page) => !!viewer && lineage(router.routesByPath[page.link.to]).every((route) => permits(viewer, permissions, route.options.staticData ?? {}))
  })
}

export function useAreas() {
  const { t } = useI18n()
  const allows = useAccess()
  const notices = useNotices()
  const visibility = useVisibility()
  const { data: options } = useListReportScopes({ query: { enabled: computed(() => allows({ permission: 'tandem.reports.read' })) } })

  return computed(() => {
    const visible = visibility.value
    const titled = (page: Page) => ({ ...page, title: page.title ?? t(page.label) })
    const branches = (options.value?.units ?? []).filter((unit) => unit.parent === null).map((unit) => ({ label: unit.path, title: unit.name, icon: Network, link: branch(unit.path) }))
    const definitions = [
      { key: 'me', icon: House, sections: [{ label: 'shell.sections.main', pages: [pages.report, pages.plugin, pages.credentials, ...(notices.value.shared ? [pages.shares] : [])] }] },
      {
        key: 'org',
        icon: LayoutGrid,
        sections: [
          { label: 'shell.sections.main', pages: [pages.overview, pages.activity, pages.breakdown, pages.spending, pages.lists] },
          { label: 'shell.sections.units', pages: branches },
        ],
      },
      {
        key: 'admin',
        icon: ShieldCheck,
        sections: [
          { label: 'shell.sections.organization', pages: [pages.units, pages.projects, pages.members, pages.groups, pages.roles, pages.bindings, pages.settings, pages.audit] },
          { label: 'shell.sections.access', pages: [pages.keys, pages.scim] },
          { label: 'shell.sections.data', pages: [pages.tokens, pages.deletions, pages.silence, pages.conversations] },
        ],
      },
      { key: 'system', icon: ServerCog, sections: [{ label: 'shell.sections.main', pages: [pages.platform, pages.organizations, pages.issuers, pages.prices, pages.exclusions, pages.records] }] },
    ]
    return definitions
      .map((area) => {
        const sections = area.sections.map((section) => ({ label: section.label, pages: section.pages.filter(visible).map(titled) })).filter((section) => section.pages.length)
        return { key: area.key, label: `shell.areas.${area.key}`, icon: area.icon, sections, entries: sections.flatMap((section) => section.pages) }
      })
      .filter((area) => area.entries.length)
  })
}

export function useActions() {
  const { t } = useI18n()
  const visibility = useVisibility()
  return computed(() => actions.filter(visibility.value).map((action) => ({ ...action, title: t(action.label) })))
}

export function useArea() {
  const matches = useMatches()
  const visible = useAreas()
  return computed(() => {
    const key = matches.value.map((match) => match.staticData.area).filter(Boolean).at(-1)
    return visible.value.find((area) => area.key === key) ?? visible.value[0]
  })
}

const crumb = shallowRef<MaybeRefOrGetter<string>>()

export function useCrumb(label: MaybeRefOrGetter<string>) {
  crumb.value = label
  onScopeDispose(() => {
    if (crumb.value === label) crumb.value = undefined
  })
}

export function useTrail() {
  const matches = useMatches()
  const { t } = useI18n()
  return computed(() => [
    ...matches.value.flatMap((match) => (match.staticData.title ? [{ id: match.id, label: t(match.staticData.title), to: match.fullPath, params: match.params }] : [])),
    ...(crumb.value ? [{ id: 'crumb', label: toValue(crumb.value), to: undefined, params: undefined }] : []),
  ])
}
