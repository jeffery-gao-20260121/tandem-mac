import {
  BadgeDollarSign,
  BellOff,
  Contact,
  Folder,
  FolderTree,
  House,
  Inbox,
  KeyRound,
  LayoutGrid,
  ListChecks,
  MessagesSquare,
  Plug,
  ScrollText,
  ShieldCheck,
  SlidersHorizontal,
  Trash2,
  Users,
} from '@lucide/vue'
import type { MaybeRefOrGetter } from 'vue'
import { linkOptions, useMatches } from '@tanstack/vue-router'
import { computed, onScopeDispose, shallowRef, toValue } from 'vue'
import { useI18n } from 'vue-i18n'
import { children } from '../../../namespaces'

const loose = { includeSearch: false }

export const areas = [
  {
    key: 'me',
    label: 'shell.areas.me',
    icon: House,
    pages: [
      { label: 'shell.pages.report', icon: House, link: linkOptions({ to: '/me', activeOptions: { exact: true, includeSearch: false } }) },
      { label: 'shell.pages.plugin', icon: Plug, link: linkOptions({ to: '/me/plugin' }) },
      { label: 'shell.pages.shares', icon: Inbox, link: linkOptions({ to: '/me/shares', activeOptions: loose }) },
    ],
    groups: [],
  },
  {
    key: 'org',
    label: 'shell.areas.org',
    icon: LayoutGrid,
    pages: [
      { label: 'shell.pages.overview', icon: House, link: linkOptions({ to: '/org', activeOptions: { exact: true, includeSearch: false } }) },
      { label: 'shell.pages.people', icon: Users, link: linkOptions({ to: '/org/people', activeOptions: loose }) },
      { label: 'shell.pages.breakdown', icon: FolderTree, link: linkOptions({ to: '/org/breakdown', activeOptions: loose }) },
      { label: 'shell.pages.lists', icon: ListChecks, link: linkOptions({ to: '/org/lists', activeOptions: loose }) },
    ],
    groups: [
      {
        label: 'shell.sections.namespaces',
        pages: children('*').map((item) => ({
          label: `sample.namespaces.${item.path}`,
          icon: Folder,
          link: linkOptions({ to: '/org/people', search: { namespace: item.path } }),
        })),
      },
    ],
  },
  {
    key: 'admin',
    label: 'shell.areas.admin',
    icon: ShieldCheck,
    pages: [
      { label: 'shell.pages.namespaces', icon: FolderTree, link: linkOptions({ to: '/admin/namespaces', activeOptions: loose }) },
      { label: 'shell.pages.members', icon: Contact, link: linkOptions({ to: '/admin/people', activeOptions: loose }) },
      { label: 'shell.pages.tokens', icon: KeyRound, link: linkOptions({ to: '/admin/tokens', activeOptions: loose }) },
      { label: 'shell.pages.settings', icon: SlidersHorizontal, link: linkOptions({ to: '/admin/settings' }) },
      { label: 'shell.pages.prices', icon: BadgeDollarSign, link: linkOptions({ to: '/admin/prices' }) },
    ],
    groups: [
      {
        label: 'shell.sections.pending',
        pages: [
          { label: 'shell.pages.deletions', icon: Trash2, link: linkOptions({ to: '/admin/deletions' }) },
          { label: 'shell.pages.silence', icon: BellOff, link: linkOptions({ to: '/admin/silence' }) },
        ],
      },
      {
        label: 'shell.sections.compliance',
        pages: [
          { label: 'shell.pages.conversations', icon: MessagesSquare, link: linkOptions({ to: '/admin/conversations', activeOptions: loose }) },
          { label: 'shell.pages.audit', icon: ScrollText, link: linkOptions({ to: '/admin/audit', activeOptions: loose }) },
        ],
      },
    ],
  },
]

export const actions = [{ label: 'shell.actions.link', icon: Plug, link: linkOptions({ to: '/me/plugin' }) }]

type Area = (typeof areas)[number]

type Page = Area['pages'][number] | Area['groups'][number]['pages'][number]

export const pages = (area: Area): Page[] => [...area.pages, ...area.groups.flatMap<Page>((group) => group.pages)]

export function useArea() {
  const matches = useMatches()
  return computed(() => {
    const key = matches.value.map((match) => match.staticData.area).filter(Boolean).at(-1)
    return areas.find((area) => area.key === key) ?? areas[0]!
  })
}

export function usePage() {
  const matches = useMatches()
  return computed(() => matches.value.map((match) => match.staticData.title).filter(Boolean).at(-1))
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
