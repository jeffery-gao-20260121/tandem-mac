<script setup lang="ts">
import type { Width } from '@tandem/components'
import type { OrganizationSummary } from '@tandem/models/api'
import type { Days, Measure } from './-components'
import { Building2, Ellipsis, PenLine, Plus, Power } from '@lucide/vue'
import { Ago, columnHelper, Confirm, DataTable, Delta, Page, Panel, Strip, tint } from '@tandem/components'
import { useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { useGetSystemOverview, useListSystemOrganizations, useUpdateSystemOrganization } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useImpersonation } from '../../../composables'
import { directory } from '../../../utils'
import { OrganizationDialog, useConsumption } from './-components'

const route = getRouteApi('/_shell/system/organizations')
const search = route.useSearch()

type Status = typeof search.value.status

const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })

const { t } = useI18n()
const formats = useFormats()
const { kinds, label, choices, change } = useConsumption()

const days = computed({
  get: () => String(search.value.days) as `${Days}`,
  set: (value) => update({ days: Number(value) as Days }),
})

const list = useCollection({ ...directory(search.value), params: () => directory(search.value).params })
const { data: overview } = useGetSystemOverview(() => ({ days: search.value.days }), { query: { placeholderData: keepPreviousData } })
const { data: spenders } = useListSystemOrganizations(() => ({ days: search.value.days, sort: '-cost', limit: 4 }), { query: { placeholderData: keepPreviousData } })
const { mutate: save, isPending: saving } = useUpdateSystemOrganization()
const { impersonate } = useImpersonation()

const placeholder = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => t('organizations.empty'))

const idle = (organization: OrganizationSummary) => organization.active && !organization.usage.turns
const tabs = computed(() => {
  const counts = list.facets.active ?? {}
  const enabled = counts.true ?? 0
  const disabled = counts.false ?? 0
  return [
    { value: 'all' as const, label: t('ui.all'), count: formats.integer(enabled + disabled) },
    { value: 'active' as const, label: t('state.active'), count: formats.integer(enabled) },
    { value: 'inactive' as const, label: t('state.inactive'), count: formats.integer(disabled) },
  ]
})

const tiles = computed(() => {
  const value = overview.value
  if (!value) return []
  const { organizations, usage, previous, members } = value
  const top = (spenders.value?.items ?? []).filter((organization) => organization.usage.cost > 0)
  const rest = usage.cost - top.reduce((sum, organization) => sum + organization.usage.cost, 0)
  return [
    {
      label: t('platform.organizations.label'),
      hint: t('platform.organizations.hint'),
      value: formats.integer(organizations.active),
      detail: t('organizations.scale.disabled', { n: formats.integer(organizations.total - organizations.active) }),
      quota: { value: organizations.active, total: organizations.total, labels: [t('organizations.scale.enabled', { n: formats.integer(organizations.active) }), t('organizations.scale.all', { n: formats.integer(organizations.total) })] as [string, string] },
    },
    {
      label: label('users'),
      hint: t('platform.users.hint'),
      value: kinds.users.format(usage.users),
      change: change('users', usage, previous),
      detail: t('platform.scale.members', { n: formats.integer(members.active) }),
      ticks: { value: usage.users, total: members.active, labels: [t('platform.scale.using', { n: formats.integer(usage.users) }), t('platform.scale.members', { n: formats.integer(members.active) })] as [string, string] },
    },
    {
      label: label('cost'),
      hint: t('figure.cost.hint'),
      value: kinds.cost.format(usage.cost),
      change: change('cost', usage, previous),
      detail: t('organizations.spenders'),
      parts: [
        ...top.map((organization) => ({ label: organization.name, value: organization.usage.cost, detail: kinds.cost.format(organization.usage.cost) })),
        ...(rest > 0.005 ? [{ label: t('ui.other'), value: rest, color: 'var(--chart-muted)', detail: kinds.cost.format(rest) }] : []),
      ],
    },
  ]
})

const editing = ref(false)
const draft = ref<Partial<OrganizationSummary>>({})
const confirming = ref(false)
const subject = ref<OrganizationSummary>()

function edit(organization: Partial<OrganizationSummary>) {
  draft.value = organization
  editing.value = true
}

function toggle(organization: OrganizationSummary) {
  if (!organization.active) return save({ organization: organization.id, data: { active: true } })
  subject.value = organization
  confirming.value = true
}

const icon = (organization: OrganizationSummary) =>
  h('span', { 'class': 'grid size-9 shrink-0 place-items-center rounded-lg', 'style': { background: `color-mix(in oklab, ${tint(organization.name)} 12%, transparent)`, color: tint(organization.name) }, 'aria-hidden': 'true' }, h(Building2, { class: 'size-4' }))

const narrow: Record<Measure, Width | undefined> = { users: '3xl', turns: undefined, tokens: '4xl', cost: undefined }
const column = columnHelper<OrganizationSummary>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.label'),
    enableHiding: false,
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-3' }, [
        icon(row.original),
        h('span', { class: 'flex min-w-0 flex-col' }, [
          h('span', { class: 'truncate font-medium' }, row.original.name),
          h('span', { class: 'truncate text-xs text-muted-foreground' }, [
            t('count.members', { n: formats.integer(row.original.members) }, row.original.members),
            row.original.external_id ? h('code', { class: 'ml-1.5' }, row.original.external_id) : null,
          ]),
        ]),
      ]),
  }),
  column.accessor('active', {
    header: () => t('term.status'),
    enableSorting: false,
    cell: ({ row }) => (idle(row.original) ? h(Badge, { variant: 'orange', dot: true }, () => t('organizations.idle')) : h(Badge, { variant: row.original.active ? 'green' : 'gray', dot: true }, () => t(row.original.active ? 'state.active' : 'state.inactive'))),
  }),
  ...(['users', 'turns', 'tokens', 'cost'] satisfies Measure[]).map((measure) =>
    column.accessor((row) => row.usage[measure], {
      id: measure,
      header: () => label(measure),
      cell: ({ row }) => {
        const delta = change(measure, row.original.usage, row.original.previous)
        return h('span', { class: 'flex flex-col items-end gap-0.5' }, [kinds[measure].format(row.original.usage[measure]), delta ? h(Delta, { change: delta, class: 'text-[11px]' }) : null])
      },
      meta: { align: 'end', from: narrow[measure] },
    }),
  ),
  column.accessor((row) => (row.seen_at ? new Date(row.seen_at).getTime() : 0), {
    id: 'seen_at',
    header: () => t('organizations.seen'),
    cell: ({ row }) => (row.original.seen_at ? h(Ago, { moment: row.original.seen_at }) : '—'),
    meta: { muted: true, from: '5xl' },
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex items-center justify-end gap-1' }, [
        h(Button, { size: 'xs', variant: 'outline', onClick: () => impersonate({ organization: row.original.id }) }, () => t('organizations.enter')),
        h(DropdownMenu, null, () => [
          h(DropdownMenuTrigger, { asChild: true }, () => h(Button, { 'variant': 'ghost', 'size': 'icon-xs', 'class': 'text-muted-foreground', 'aria-label': t('ui.actions') }, () => h(Ellipsis))),
          h(DropdownMenuContent, { align: 'end' }, () => [
            h(DropdownMenuItem, { onSelect: () => edit(row.original) }, () => [h(PenLine), t('organizations.rename')]),
            h(DropdownMenuItem, { variant: row.original.active ? 'destructive' : 'default', disabled: saving.value, onSelect: () => toggle(row.original) }, () => [h(Power), t(row.original.active ? 'ui.disable' : 'ui.enable')]),
          ]),
        ]),
      ]),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.system.organizations')" :description="t('organizations.about')">
    <template #actions>
      <Button size="sm" @click="edit({})">
        <Plus />
        {{ t('organizations.create') }}
      </Button>
    </template>

    <template #filters>
      <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="days" :aria-label="t('platform.days')" @update:model-value="(value) => value && (days = value as typeof days)">
        <ToggleGroupItem v-for="option in choices" :key="option.value" :value="option.value">
          {{ option.label }}
        </ToggleGroupItem>
      </ToggleGroup>
    </template>

    <Strip v-if="tiles.length" :items="tiles" />
    <Skeleton v-else class="h-24 rounded-xl bg-foreground/5" />

    <Panel :title="t('organizations.list')" flush class="transition-opacity" :class="{ 'opacity-60': list.stale }">
      <DataTable
        :collection="list"
        name="system-organizations"
        :columns="columns"
      >
        <template #filters>
          <Tabs :model-value="search.status" @update:model-value="(status) => update({ status: status as Status })">
            <TabsList class="h-8">
              <TabsTrigger v-for="tab in tabs" :key="tab.value" :value="tab.value" class="px-2.5 text-xs">
                {{ tab.label }}
                <Badge variant="count">
                  {{ tab.count }}
                </Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <OrganizationDialog v-model:open="editing" :organization="draft" />

    <Confirm v-model:open="confirming" :title="t('organizations.disable.title', { name: subject?.name })" :description="t('organizations.disable.detail')" :action="t('ui.disable')" @confirm="subject && save({ organization: subject.id, data: { active: false } })" />
  </Page>
</template>
