<script setup lang="ts">
import type { Bar, Series } from '@tandem/components'
import type { Member, MemberInput } from '@tandem/models/api'
import { Download, Ellipsis, Plus, Upload, VenetianMask } from '@lucide/vue'
import { download } from '@tandem/common'
import { Breakdown, Chart, columnHelper, Confirm, DataTable, Page, palette, Panel, Person, Picker, Strip, Summary } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { addGroupMember, getListMembersQueryKey, getListMembersUrl, listMembers, saveMember, useGetOrgOverview, useListGroups, useListMembers, useListOrgMembers, useListUnits } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Tabs, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { useQueryClient } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useFigures, useIdentity, useImpersonation, useNames } from '../../../composables'
import { branches, counted } from '../../../utils'
import { AssignDialog, ImportDialog, MemberDialog } from './-components'

type View = 'all' | 'active' | 'unassigned' | 'inactive'

const route = getRouteApi('/_shell/admin/members')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const client = useQueryClient()
const { unit } = useNames()
const { me } = useIdentity()
const { impersonate } = useImpersonation()

const writable = computed(() => allows({ permission: 'iam.members.write' }))
const reports = computed(() => allows({ permission: 'tandem.reports.read' }))
const grouping = computed(() => allows({ permission: 'iam.groups.write' }))
const placing = computed(() => allows({ permission: 'iam.units.read' }))
const admin = computed(() => !!me.value?.admin)

const view = computed<View>(() => (search.value.unassigned ? 'unassigned' : search.value.status || 'all'))
const list = useCollection({
  fetch: listMembers,
  key: getListMembersQueryKey,
  url: getListMembersUrl,
  params: () => ({
    unit: search.value.unit ? [search.value.unit] : undefined,
    unassigned: view.value === 'unassigned' || undefined,
    status: view.value === 'all' ? undefined : [view.value === 'unassigned' ? ('active' as const) : view.value],
  }),
  sort: [{ id: 'name', desc: false }],
})
const { data: roster } = useListMembers(() => ({ limit: 1, status: ['active' as const] }))
const { data: loose } = useListMembers(() => ({ limit: 1, status: ['active' as const], unassigned: true }))
const { data: units } = useListUnits({ query: { enabled: placing } })
const { data: groups } = useListGroups(() => ({ limit: 200 }), { query: { enabled: computed(() => allows({ permission: 'iam.groups.read' })) } })
const { data: overview } = useGetOrgOverview(() => ({ range: 'week' as const }), { query: { enabled: reports } })
const { data: activity } = useListOrgMembers(() => ({ range: 'week' as const, status: ['active' as const], limit: 200 }), { query: { enabled: reports } })

const placeholder = usePlaceholder({ isPending: computed(() => list.pending), error: computed(() => list.error) }, () => t('members.empty'))
const { tiles, labels, titles, partial, series, figure } = useFigures(overview)

const teams = computed(() => new Map((groups.value?.items ?? []).map((group) => [group.slug, group.name])))
const usage = computed(() => new Map((activity.value?.items ?? []).map((item) => [item.email, item])))

const active = computed(() => roster.value?.total ?? 0)
const counts = computed<Record<View, number>>(() => {
  const inactive = roster.value?.facets.status?.inactive ?? 0
  return { all: active.value + inactive, active: active.value, unassigned: loose.value?.total ?? 0, inactive }
})
const choose = (value: View) => update({ status: value === 'active' || value === 'inactive' ? value : '', unassigned: value === 'unassigned', unit: value === 'unassigned' ? '' : search.value.unit })

const accounts = computed<Bar[]>(() => (['team', 'api', 'none'] as const).map((account, index) => ({ label: t(`account.${account}`), value: roster.value?.facets.account?.[account] ?? 0, color: palette[index] })))
const plugins = computed<Bar[]>(() =>
  (['normal', 'stale', 'silent', 'unbound'] as const).map((state, index) => ({ label: t(`status.${state}`), value: activity.value?.facets.plugin?.[state] ?? 0, color: palette[index] })),
)
const using = computed(() => figure('users')?.value ?? 0)
const bound = computed(() => plugins.value.slice(0, 3).reduce((sum, item) => sum + (item.value ?? 0), 0))

const metrics = computed(() => [
  { label: t('membership.active'), value: formats.integer(active.value), detail: t('members.others', { n: formats.integer(counts.value.inactive) }), parts: counted(accounts.value, formats.integer) },
  ...(reports.value
    ? [
        { label: t('members.using'), value: formats.integer(using.value), hint: tiles.value.users?.hint, ticks: { value: using.value, total: active.value, labels: [t('count.members', { n: formats.integer(using.value) }, using.value), t('ui.everyone', { n: formats.integer(active.value) })] as [string, string] }, change: tiles.value.users?.change, detail: t('members.idle', { n: formats.integer(Math.max(0, active.value - using.value)) }) },
        { label: t('members.bound'), value: formats.integer(bound.value), hint: t('members.binding'), ticks: { value: bound.value, total: active.value, labels: [t('count.members', { n: formats.integer(bound.value) }, bound.value), t('ui.everyone', { n: formats.integer(active.value) })] as [string, string], color: 'var(--chart-3)' }, detail: t('members.loose', { n: formats.integer(Math.max(0, active.value - bound.value)) }) },
      ]
    : []),
  {
    label: t('ui.unassigned'),
    value: formats.integer(counts.value.unassigned),
    detail: counts.value.unassigned ? t('members.assign') : t('members.placed'),
    ticks: { value: counts.value.unassigned, total: active.value, labels: [t('count.members', { n: formats.integer(counts.value.unassigned) }, counts.value.unassigned), t('ui.everyone', { n: formats.integer(active.value) })] as [string, string], color: 'var(--chart-2)' },
  },
])

const weeklySummary = computed(() => {
  const users = figure('users')
  const fresh = figure('new_users')
  return [
    { label: t('members.using'), value: formats.integer(users?.value ?? 0), change: tiles.value.users?.change },
    { label: t('figure.new_users.label'), value: formats.integer(fresh?.value ?? 0), change: tiles.value.new_users?.change },
    { label: t('members.peak'), value: formats.integer(Math.max(0, ...(users?.series ?? []).map((value) => value ?? 0))) },
  ]
})
const weekly = computed<Series[]>(() =>
  (['users', 'new_users'] as const).flatMap((name, index) => {
    const item = figure(name)
    return item ? [series(name, item.series, palette[index], index ? 'line' : 'area')] : []
  }),
)

const unassigned = ':unassigned'
const places = computed(() => [{ value: '', label: t('members.everywhere') }, ...branches(units.value ?? [])])
const targets = computed(() => [{ value: unassigned, label: t('ui.unassigned') }, ...branches(units.value ?? [])])
const manual = computed(() => (groups.value?.items ?? []).filter((group) => group.source === 'manual').map((group) => ({ value: group.slug, label: group.name, detail: group.slug })))

const editing = ref(false)
const importing = ref(false)
const target = ref<Member>()
const assigning = ref<'unit' | 'group'>()
const confirming = ref<'activate' | 'deactivate'>()
const selection = ref<string[]>([])
const pending = ref(false)
const subject = ref<Member>()

function edit(member?: Member) {
  target.value = member
  editing.value = true
}

function template() {
  download({ name: 'tandem-members.csv', type: 'text/csv;charset=utf-8', content: '﻿email,name,unit,manager,timezone,account,status\n' })
}

const body = (member: Member, patch: Partial<MemberInput>): MemberInput => ({
  name: member.name,
  unit: member.unit ?? undefined,
  manager: member.manager ?? undefined,
  timezone: member.timezone,
  account: member.account,
  status: member.status,
  attributes: member.attributes,
  ...patch,
})

async function apply(emails: string[], change: (member: Member) => Promise<unknown>, done: (count: number) => string) {
  pending.value = true
  const chosen = list.items.filter((member) => emails.includes(member.email))
  const results = await Promise.allSettled(chosen.map(change))
  pending.value = false
  await client.invalidateQueries()
  const failed = results.filter((result) => result.status === 'rejected').length
  if (chosen.length - failed) toast.success(done(chosen.length - failed))
  if (failed) toast.error(t('members.bulk.failed', { n: failed }))
  selection.value = []
  assigning.value = undefined
  confirming.value = undefined
}

function move(value: string) {
  const path = value === unassigned ? undefined : value
  return apply(selection.value, (member) => saveMember(member.email, body(member, { unit: path })), (count) => t('members.bulk.moved', { n: count, unit: path ? unit(path) : t('ui.unassigned') }))
}

function enroll(slug: string) {
  return apply(selection.value, (member) => addGroupMember(slug, member.email), (count) => t('members.bulk.grouped', { n: count, group: teams.value.get(slug) ?? slug }))
}

function toggle(status: Member['status'], emails: string[]) {
  const editable = emails.filter((email) => list.items.find((member) => member.email === email)?.source !== 'synced')
  return apply(editable, (member) => saveMember(member.email, body(member, { status })), (count) => t('members.bulk.changed', { n: count }))
}

function ask(member: Member) {
  subject.value = member
  if (member.status === 'active') confirming.value = 'deactivate'
  else toggle('active', [member.email])
}

const confirmed = () => toggle(confirming.value === 'deactivate' ? 'inactive' : 'active', subject.value ? [subject.value.email] : selection.value)

const sourceTones = { manual: 'gray', external: 'blue', synced: 'orange' } as const
const pluginTones = { normal: 'green', stale: 'orange', silent: 'red', unbound: 'gray' } as const

const column = columnHelper<Member>()
const columns = computed(() =>
  column.columns([
    column.accessor('name', {
      header: () => t('members.name'),
      cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }, () => h('span', { class: 'truncate text-xs text-muted-foreground @2xl/table:hidden' }, unit(row.original.unit))),
    }),
    column.accessor((row) => row.unit ?? '', {
      id: 'unit',
      header: () => t('term.unit'),
      meta: { from: '2xl' },
      cell: ({ row }) =>
        row.original.unit === null
          ? h(Badge, { variant: 'orange' }, () => t('ui.unassigned'))
          : placing.value
            ? h('span', { class: 'flex flex-col' }, [h('span', unit(row.original.unit)), h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.unit)])
            : h('span', { class: 'font-mono text-xs' }, row.original.unit),
    }),
    column.accessor('manager', { header: () => t('term.manager'), cell: ({ getValue }) => getValue() ?? '—', enableSorting: false, meta: { muted: true, from: '5xl' } }),
    column.accessor('status', {
      header: () => t('term.status'),
      cell: ({ row }) =>
        h('span', { class: 'flex flex-wrap gap-1' }, [
          h(Badge, { variant: row.original.status === 'active' ? 'green' : 'gray', dot: true }, () => t(`membership.${row.original.status}`)),
          h(Badge, { variant: sourceTones[row.original.source] }, () => t(`source.${row.original.source}`)),
        ]),
      meta: { facet: (value: string) => t(`membership.${value}`) },
    }),
    column.accessor('source', { id: 'source', header: () => t('term.source'), cell: ({ getValue }) => t(`source.${getValue()}`), meta: { hidden: true, facet: (value: string) => t(`source.${value}`) } }),
    column.accessor('account', { id: 'account', header: () => t('term.account'), cell: ({ getValue }) => t(`account.${getValue()}`), meta: { hidden: true, facet: (value: string) => t(`account.${value}`) } }),
    ...(reports.value
      ? [
          column.display({
            id: 'turns',
            header: () => t('members.turns'),
            cell: ({ row }) => {
              const item = usage.value.get(row.original.email)
              return h('span', { class: 'flex flex-col items-end' }, [
                formats.integer(item?.turns ?? 0),
                h(Badge, { variant: pluginTones[item?.plugin ?? 'unbound'] }, () => t(`status.${item?.plugin ?? 'unbound'}`)),
              ])
            },
            meta: { align: 'end' },
          }),
        ]
      : []),
    column.accessor('groups', {
      header: () => t('term.groups'),
      cell: ({ getValue }) =>
        getValue().length ? h('span', { class: 'flex max-w-56 flex-wrap gap-1' }, getValue().map((group) => h(Badge, { key: group, variant: 'blue' }, () => teams.value.get(group) ?? group))) : '—',
      enableSorting: false,
      meta: { muted: true, from: '4xl' },
    }),
    ...(writable.value || admin.value
      ? [
          column.display({
            id: 'actions',
            cell: ({ row }) =>
              h('span', { class: 'flex items-center justify-end gap-1' }, [
                writable.value && h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original) }, () => t('ui.edit')),
                h(DropdownMenu, null, () => [
                  h(DropdownMenuTrigger, { asChild: true }, () => h(Button, { 'variant': 'ghost', 'size': 'icon-xs', 'class': 'text-muted-foreground', 'aria-label': t('ui.actions') }, () => h(Ellipsis))),
                  h(DropdownMenuContent, { align: 'end' }, () => [
                    writable.value && h(DropdownMenuItem, { disabled: row.original.source === 'synced', onSelect: () => ask(row.original) }, () => t(row.original.status === 'active' ? 'ui.disable' : 'ui.enable')),
                    writable.value && admin.value && h(DropdownMenuSeparator),
                    admin.value &&
                      h(
                        DropdownMenuItem,
                        {
                          disabled: row.original.status !== 'active' || row.original.email === me.value?.member?.email,
                          onSelect: () => me.value?.organization && impersonate({ organization: me.value.organization.id, member: row.original.email }),
                        },
                        () => [h(VenetianMask), t('impersonation.view')],
                      ),
                  ]),
                ]),
              ]),
            meta: { align: 'end' },
          }),
        ]
      : []),
  ]),
)
</script>

<template>
  <Page :title="t('shell.pages.admin.members')" :description="t('members.note')">
    <template v-if="writable" #actions>
      <Button variant="outline" size="sm" @click="template">
        <Download />
        {{ t('members.template') }}
      </Button>
      <Button variant="outline" size="sm" @click="importing = true">
        <Upload />
        {{ t('members.import') }}
      </Button>
      <Button size="sm" @click="edit()">
        <Plus />
        {{ t('members.create') }}
      </Button>
    </template>

    <template v-if="placing" #filters>
      <Picker :model-value="search.unit" :options="places" :label="t('term.unit')" @update:model-value="(value) => update({ unit: value, unassigned: false })" />
    </template>

    <Strip :items="metrics" />

    <div class="grid items-stretch gap-4 lg:grid-cols-3">
      <Panel v-if="reports" class="lg:col-span-2" :title="t('members.weekly')" :description="t('members.trend')">
        <Chart :labels="labels" :titles="titles" :series="weekly" :partial="partial" :format="formats.integer" :height="220" />
        <template #footer>
          <Summary :items="weeklySummary" />
        </template>
      </Panel>
      <Panel :class="{ 'lg:col-span-3': !reports }" :title="reports ? t('members.plugins') : t('term.account')" :description="reports ? t('members.binding') : t('members.mix')">
        <Breakdown :items="reports ? plugins : accounts" :label="t('term.headcount')" :format="formats.integer" />
        <template #footer>
          <Summary :items="(reports ? plugins : accounts).slice(0, 3).map((item) => ({ label: item.label, value: formats.integer(item.value ?? 0) }))" />
        </template>
      </Panel>
    </div>

    <Panel :title="t('members.list')" flush>
      <DataTable
        :collection="list"
        v-model:selection="selection"
        name="members"
        :columns="columns"
        :selectable="writable || grouping"
        :identify="(row) => row.email"
      >
        <template #bulk="{ selection: chosen }">
          <Button v-if="writable && placing" size="xs" variant="secondary" :disabled="pending" @click="assigning = 'unit'">{{ t('members.bulk.move') }}</Button>
          <Button v-if="grouping && manual.length" size="xs" variant="secondary" :disabled="pending" @click="assigning = 'group'">{{ t('members.bulk.group') }}</Button>
          <Button v-if="writable" size="xs" variant="secondary" :disabled="pending" @click="toggle('active', chosen)">{{ t('ui.enable') }}</Button>
          <Button v-if="writable" size="xs" variant="secondary" :disabled="pending" @click="(subject = undefined), (confirming = 'deactivate')">{{ t('ui.disable') }}</Button>
        </template>
        <template #filters>
          <Tabs :model-value="view" @update:model-value="(value) => choose(value as View)">
            <TabsList class="h-8">
              <TabsTrigger v-for="key in ['all', 'active', 'unassigned', 'inactive'] as View[]" :key="key" :value="key" class="px-2.5 text-xs">
                {{ key === 'all' ? t('ui.all') : key === 'unassigned' ? t('ui.unassigned') : t(`membership.${key}`) }}
                <Badge variant="count">{{ formats.integer(counts[key]) }}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <MemberDialog v-if="editing" v-model:open="editing" :member="target" />
    <ImportDialog v-if="importing" v-model:open="importing" />
    <AssignDialog
      v-if="assigning"
      :open="!!assigning"
      :title="assigning === 'unit' ? t('members.bulk.move') : t('members.bulk.group')"
      :description="t('ui.selected', { n: selection.length })"
      :label="assigning === 'unit' ? t('term.unit') : t('term.groups')"
      :options="assigning === 'unit' ? targets : manual"
      :pending="pending"
      @update:open="(value) => !value && (assigning = undefined)"
      @pick="(value) => (assigning === 'unit' ? move(value) : enroll(value))"
    />
    <Confirm
      :open="confirming === 'deactivate'"
      :title="subject ? t('members.disable.one', { name: subject.name }) : t('members.disable.many', { n: selection.length })"
      :description="t('members.deactivate')"
      :action="t('ui.disable')"
      @update:open="(value) => !value && (confirming = undefined)"
      @confirm="confirmed"
    />
  </Page>
</template>
