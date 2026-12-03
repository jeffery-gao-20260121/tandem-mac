<script setup lang="ts">
import type { OrganizationSummary } from '@tandem/models/api'
import { Plus } from '@lucide/vue'
import { columnHelper, Confirm, DataTable, Page, Panel, Tag } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { useListSystemOrganizations, useUpdateSystemOrganization } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useImpersonation } from '../../../composables'
import { OrganizationDialog } from './-components'

const { t, n } = useI18n()

const { data: organizations, isPending, error } = useListSystemOrganizations()
const { mutate: update } = useUpdateSystemOrganization()
const { impersonate } = useImpersonation()

const placeholder = usePlaceholder({ isPending, error }, () => t('organizations.empty'))

const editing = ref(false)
const draft = ref<Partial<OrganizationSummary>>({})
const confirming = ref(false)
const subject = ref<OrganizationSummary>()

function edit(organization: Partial<OrganizationSummary>) {
  draft.value = organization
  editing.value = true
}

function toggle(organization: OrganizationSummary) {
  if (!organization.active) return update({ organization: organization.id, data: { active: true } })
  subject.value = organization
  confirming.value = true
}

const column = columnHelper<OrganizationSummary>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.label'), cell: ({ getValue }) => h('span', { class: 'font-medium' }, getValue()) }),
  column.accessor('external_id', { header: () => t('organizations.external'), cell: ({ getValue }) => h('code', { class: 'text-xs' }, getValue() ?? '—'), meta: { muted: true } }),
  column.accessor('members', { header: () => t('term.headcount'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.accessor('active', {
    header: () => t('term.status'),
    cell: ({ getValue }) => h(Tag, { tone: getValue() ? 'green' : 'gray', dot: true }, () => t(getValue() ? 'state.active' : 'state.inactive')),
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1.5' }, [
        h(Button, { size: 'xs', onClick: () => impersonate({ organization: row.original.id }) }, () => t('organizations.enter')),
        h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original) }, () => t('organizations.rename')),
        h(Button, { variant: 'outline', size: 'xs', onClick: () => toggle(row.original) }, () => t(row.original.active ? 'ui.disable' : 'ui.enable')),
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

    <Panel :title="t('organizations.list')" flush>
      <DataTable :columns="columns" :data="organizations ?? []" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <OrganizationDialog v-model:open="editing" :organization="draft" />

    <Confirm v-model:open="confirming" :title="t('organizations.disable.title', { name: subject?.name })" :description="t('organizations.disable.detail')" :action="t('ui.disable')" @confirm="subject && update({ organization: subject.id, data: { active: false } })" />
  </Page>
</template>
