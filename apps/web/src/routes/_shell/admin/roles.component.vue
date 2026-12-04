<script setup lang="ts">
import type { Role } from '@tandem/models/api'
import { Pencil, Plus, Trash2 } from '@lucide/vue'
import type { Bar } from '@tandem/components'
import { Board, columnHelper, Confirm, DataTable, Page, palette, Panel, Strip } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListRolesQueryKey, getListRolesUrl, listRoles, useDeleteRole, useListRoles } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../../../composables'
import { Matrix, RoleDialog } from './-components'
import { counted } from '../../../utils'

const route = getRouteApi('/_shell/admin/roles')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { title } = useRegistry()

const { data: listing } = useListRoles(() => ({ limit: 200 }))
const table = useCollection({ fetch: listRoles, key: getListRolesQueryKey, url: getListRolesUrl })
const roles = computed(() => listing.value?.items)
const { mutate: remove } = useDeleteRole()

const writable = computed(() => allows({ permission: 'iam.roles.write' }))
const placeholder = usePlaceholder({ isPending: computed(() => table.pending), error: computed(() => table.error) }, () => t('ui.empty'))
const selected = computed(() => roles.value?.find((role) => role.slug === search.value.role) ?? roles.value?.find((role) => !role.implicit))

const editing = ref(false)
const target = ref<Role>()
const deleting = ref(false)

function edit(role?: Role) {
  target.value = role
  editing.value = true
}

function erase() {
  if (!selected.value) return
  remove({ role: selected.value.slug })
  navigate({ search: { role: '' }, replace: true })
}

const metrics = computed(() => {
  const list = (roles.value ?? []).filter((role) => !role.implicit)
  const kinds: Bar[] = [
    { label: t('roles.predefined'), value: list.filter((role) => role.predefined).length, color: palette[0] },
    { label: t('roles.custom'), value: list.filter((role) => !role.predefined).length, color: palette[1] },
  ]
  const top = [...list].sort((a, b) => b.bindings - a.bindings)[0]
  const custom = list.filter((role) => !role.predefined).length
  const unused = list.filter((role) => !role.predefined && !role.bindings).length
  const bound = list.reduce((sum, role) => sum + role.bindings, 0)
  const spread = [...list]
    .filter((role) => role.bindings)
    .sort((a, b) => b.bindings - a.bindings)
    .map((role, index) => ({ label: title(role), value: role.bindings, color: palette[index % palette.length] }))
  return [
    { label: t('roles.total'), value: formats.integer(list.length), parts: counted(kinds, formats.integer), detail: kinds.map((kind) => `${kind.label} ${formats.integer(kind.value ?? 0)}`).join(' · ') },
    { label: t('term.bindings'), value: formats.integer(bound), parts: counted(spread, formats.integer, t('ui.other')), detail: t('roles.spread', { n: formats.integer(spread.length) }) },
    { label: t('roles.top'), value: top ? formats.integer(top.bindings) : '—', ticks: { value: top?.bindings ?? 0, total: bound, labels: [top ? title(top) : '—', t('ui.total', { n: formats.integer(bound) }, bound)] as [string, string] }, detail: top ? title(top) : t('roles.zero.custom') },
    {
      label: t('roles.unused'),
      value: formats.integer(unused),
      hint: t('roles.idle'),
      detail: unused ? t('roles.idle') : t(custom ? 'roles.zero.used' : 'roles.zero.custom'),
      ticks: { value: unused, total: custom, labels: [t('roles.unbound', { n: formats.integer(unused) }), t('roles.customs', { n: formats.integer(custom) })] as [string, string], color: 'var(--chart-2)' },
    },
  ]
})

const column = columnHelper<Role>()
const columns = column.columns([
  column.accessor('slug', {
    header: () => t('term.role'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col' }, [
        h('span', { class: ['font-medium', row.original.slug === selected.value?.slug && 'text-primary'] }, title(row.original)),
        h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.slug),
      ]),
  }),
  column.accessor('predefined', {
    header: () => t('term.kind'),
    cell: ({ row }) =>
      h('span', { class: 'flex gap-1' }, [
        h(Badge, { variant: row.original.predefined ? 'gray' : 'blue' }, () => t(row.original.predefined ? 'roles.predefined' : 'roles.custom')),
        row.original.implicit ? h(Badge, { variant: 'orange' }, () => t('roles.implicit')) : null,
      ]),
  }),
  column.accessor('permissions', { header: () => t('term.permissions'), cell: ({ getValue }) => formats.integer(getValue().length), meta: { align: 'end' } }),
  column.accessor('bindings', { header: () => t('term.bindings'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.roles')" :description="t('roles.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="edit()">
        <Plus />
        {{ t('roles.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Board>
      <Panel :title="t('roles.list')" flush>
        <DataTable
          :collection="table"
          name="roles"
          :columns="columns"
          @open="(role) => navigate({ search: { role: role.slug }, replace: true })"
        >
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>

      <Panel v-if="selected" :title="title(selected)" :description="selected.predefined ? t(selected.implicit ? 'roles.member' : 'roles.fixed') : selected.description || t('roles.custom')">
        <template v-if="writable && !selected.predefined" #actions>
          <Button variant="outline" size="sm" class="font-normal" @click="edit(selected)">
            <Pencil class="text-muted-foreground" />
            {{ t('ui.edit') }}
          </Button>
          <Button variant="outline" size="sm" class="font-normal text-bad hover:text-bad" :disabled="selected.bindings > 0" :title="selected.bindings > 0 ? t('roles.used') : undefined" @click="deleting = true">
            <Trash2 />
            {{ t('ui.delete') }}
          </Button>
        </template>
        <p class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span>{{ t('roles.count', { n: formats.integer(selected.permissions.length) }, selected.permissions.length) }}</span>
          <span>·</span>
          <span>{{ t('roles.usage', { n: formats.integer(selected.bindings) }, selected.bindings) }}</span>
          <template v-if="selected.base">
            <span>·</span>
            <span>{{ t('roles.based', { role: title({ slug: selected.base, name: '', predefined: true }) }) }}</span>
          </template>
        </p>
        <Matrix :model-value="selected.permissions" />
      </Panel>
    </Board>

    <RoleDialog v-model:open="editing" :role="target" />
    <Confirm v-if="selected" v-model:open="deleting" :title="t('roles.remove.title', { name: title(selected) })" :description="t('roles.remove.detail')" :action="t('ui.delete')" @confirm="erase" />
  </Page>
</template>
