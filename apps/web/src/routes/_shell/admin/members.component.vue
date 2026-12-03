<script setup lang="ts">
import type { Member } from '@tandem/models/api'
import { CircleDot, Download, Ellipsis, Network, Plus, Search, Tags, Upload, VenetianMask } from '@lucide/vue'
import { download } from '@tandem/common'
import { Choice, columnHelper, DataTable, Metric, Page, Panel, Person, Picker, Tag } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { useListGroups, useListMembers, useListUnits } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity, useImpersonation, useNames } from '../../../composables'
import { branches } from '../../../utils'
import { ImportDialog, MemberDialog } from './-components'

const route = getRouteApi('/_shell/admin/members')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { unit } = useNames()
const { me } = useIdentity()
const { impersonate } = useImpersonation()

const { data: units } = useListUnits()
const { data: groups } = useListGroups({ query: { enabled: computed(() => allows({ permission: 'iam.groups.read' })) } })
const { data: members, isPending, error } = useListMembers(() => ({
  unit: search.value.unit || undefined,
  unassigned: search.value.unassigned || undefined,
  status: search.value.status || undefined,
  source: search.value.source || undefined,
}))

const writable = computed(() => allows({ permission: 'iam.members.write' }))
const viewable = computed(() => !!me.value?.admin)
const placeholder = usePlaceholder({ isPending, error }, () => t('members.empty'))
const names = computed(() => new Map((members.value ?? []).map((member) => [member.email, member.name])))
const teams = computed(() => new Map((groups.value ?? []).map((group) => [group.slug, group.name])))

const summary = computed(() => {
  const list = members.value ?? []
  const active = list.filter((member) => member.status === 'active')
  const count = (account: Member['account']) => formats.integer(active.filter((member) => member.account === account).length)
  return [
    { label: t('membership.active'), value: formats.integer(active.length) },
    { label: t('term.seats'), value: formats.integer(active.filter((member) => member.account !== 'none').length), detail: t('members.accounts', { team: count('team'), api: count('api') }) },
    { label: t('ui.unassigned'), value: formats.integer(active.filter((member) => member.unit === null).length) },
    { label: t('membership.inactive'), value: formats.integer(list.length - active.length) },
  ]
})

const unassigned = ':unassigned'
const place = computed(() => (search.value.unassigned ? unassigned : search.value.unit))
const places = computed(() => [{ value: '', label: t('members.everywhere') }, { value: unassigned, label: t('ui.unassigned') }, ...branches(units.value ?? [])])
const statuses = computed(() => [{ value: '' as const, label: t('members.statuses') }, ...(['active', 'inactive'] as const).map((value) => ({ value, label: t(`membership.${value}`) }))])
const sources = computed(() => [{ value: '' as const, label: t('members.sources') }, ...(['manual', 'external', 'synced'] as const).map((value) => ({ value, label: t(`source.${value}`) }))])

function choose(value: string) {
  update(value === unassigned ? { unit: '', unassigned: true } : { unit: value, unassigned: false })
}

const editing = ref(false)
const importing = ref(false)
const target = ref<Member>()

function edit(member?: Member) {
  target.value = member
  editing.value = true
}

function template() {
  download({ name: 'tandem-members.csv', type: 'text/csv;charset=utf-8', content: '﻿email,name,unit,manager,timezone,account,status\n' })
}

const tones = { manual: 'gray', external: 'blue', synced: 'orange' } as const

const column = columnHelper<Member>()
const columns = column.columns([
  column.accessor('name', { header: () => t('members.name'), cell: ({ row }) => h(Person, { name: row.original.name }) }),
  column.accessor('email', { header: () => t('term.email'), meta: { muted: true } }),
  column.accessor('unit', {
    header: () => t('term.unit'),
    cell: ({ getValue }) => {
      const path = getValue()
      return path === null
        ? h(Tag, { tone: 'orange' }, () => t('ui.unassigned'))
        : h('span', { class: 'flex flex-col' }, [h('span', unit(path)), h('span', { class: 'font-mono text-xs text-muted-foreground' }, path)])
    },
  }),
  column.accessor('manager', { header: () => t('term.manager'), cell: ({ getValue }) => (getValue() ? (names.value.get(getValue()!) ?? getValue()) : '—'), meta: { muted: true } }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => t(`account.${getValue()}`) }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Tag, { tone: getValue() === 'active' ? 'green' : 'gray', dot: true }, () => t(`membership.${getValue()}`)) }),
  column.accessor('source', { header: () => t('term.source'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()] }, () => t(`source.${getValue()}`)) }),
  column.accessor('groups', {
    header: () => t('term.groups'),
    cell: ({ getValue }) => (getValue().length ? h('span', { class: 'flex max-w-56 flex-wrap gap-1' }, getValue().map((group) => h(Tag, { key: group, tone: 'blue', title: group }, () => teams.value.get(group) ?? group))) : '—'),
    meta: { muted: true },
  }),
  ...(writable.value || viewable.value
    ? [
        column.display({
          id: 'actions',
          cell: ({ row }) =>
            h('span', { class: 'flex items-center justify-end gap-1' }, [
              writable.value && h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original) }, () => t('ui.edit')),
              viewable.value &&
                h(DropdownMenu, null, () => [
                  h(DropdownMenuTrigger, { asChild: true }, () => h(Button, { 'variant': 'ghost', 'size': 'icon-xs', 'class': 'text-muted-foreground', 'aria-label': t('ui.actions') }, () => h(Ellipsis))),
                  h(DropdownMenuContent, { align: 'end' }, () =>
                    h(
                      DropdownMenuItem,
                      {
                        disabled: row.original.status !== 'active' || row.original.email === me.value?.member?.email,
                        onSelect: () => me.value?.organization && impersonate({ organization: me.value.organization.id, member: row.original.email }),
                      },
                      () => [h(VenetianMask), t('impersonation.view')],
                    ),
                  ),
                ]),
            ]),
          meta: { align: 'end' },
        }),
      ]
    : []),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.members')" :description="t('members.note')">
    <template v-if="writable" #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="template">
        <Download class="text-muted-foreground" />
        {{ t('members.template') }}
      </Button>
      <Button variant="outline" size="sm" class="font-normal" @click="importing = true">
        <Upload class="text-muted-foreground" />
        {{ t('members.import') }}
      </Button>
      <Button size="sm" @click="edit()">
        <Plus />
        {{ t('members.create') }}
      </Button>
    </template>

    <template #filters>
      <Picker :model-value="place" class="w-56" :options="places" :label="t('term.unit')" :icon="Network" @update:model-value="choose" />
      <Choice :model-value="search.status" :options="statuses" :label="t('term.status')" :icon="CircleDot" @update:model-value="(status) => update({ status })" />
      <Choice :model-value="search.source" :options="sources" :label="t('term.source')" :icon="Tags" @update:model-value="(source) => update({ source })" />
      <InputGroup class="h-8 w-56 sm:ml-auto">
        <InputGroupInput :model-value="search.query" class="text-[13px]" :placeholder="t('members.search')" :aria-label="t('members.search')" @update:model-value="(query: string | number) => update({ query: String(query) })" />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
    </template>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="item in summary" :key="item.label" v-bind="item" />
    </div>

    <Panel :title="t('members.list')" flush>
      <DataTable :columns="columns" :data="members ?? []" :search="search.query" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <MemberDialog v-model:open="editing" :member="target" />
    <ImportDialog v-model:open="importing" />
  </Page>
</template>
