<script setup lang="ts">
import type { Label, ListOrgLabelsParams, ProjectInput } from '@tandem/models/api'
import { Folder, FolderGit2, FolderX } from '@lucide/vue'
import { columnHelper, DataTable, Panel } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListOrgLabelsQueryKey, getListOrgLabelsUrl, listOrgLabels } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { h, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { ProjectDialog } from '../../../../components'
import { useGlossary } from '../../../../composables'

const props = defineProps<{ scope?: string; range: ListOrgLabelsParams['range'] }>()

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { label } = useGlossary()

const list = useCollection({
  fetch: listOrgLabels,
  key: getListOrgLabelsQueryKey,
  url: getListOrgLabelsUrl,
  params: () => ({ scope: props.scope, project: 'none', range: props.range }),
  sort: [{ id: 'cost', desc: true }],
  exportable: () => allows({ permission: 'tandem.reports.export' }),
})
const empty = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => t('spending.labels.empty'))

const icons: Record<string, typeof Folder> = { repository: FolderGit2, folder: Folder }
const kind = (key: string) => (key ? label(key) : t('spending.labels.none'))

const creating = ref(false)
const preset = ref<Partial<ProjectInput>>({})

function create(row: Label) {
  const name = row.value.split('/').pop() || row.value
  const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').slice(0, 64).replace(/^-+|-+$/g, '')
  preset.value = { slug, name, rules: [{ priority: 100, selector: { [row.key]: row.value } }] }
  creating.value = true
}

const column = columnHelper<Label>()
const columns = column.columns([
  column.accessor('key', {
    header: () => t('spending.labels.label'),
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-2.5' }, [
        h('span', { class: 'grid size-7 shrink-0 place-items-center rounded-md bg-muted text-muted-foreground' }, [h(icons[row.original.key] ?? FolderX, { class: 'size-3.5' })]),
        h('span', { class: 'flex min-w-0 flex-col' }, [
          h('span', { class: 'truncate font-medium' }, row.original.value || kind(row.original.key)),
          row.original.value ? h('span', { class: 'text-xs text-muted-foreground' }, kind(row.original.key)) : null,
        ]),
      ]),
    enableSorting: false,
    meta: { facet: kind },
  }),
  column.accessor('users', { header: () => t('figure.users.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end', from: '3xl' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end', from: '4xl' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  ...(allows({ permission: 'iam.projects.write' })
    ? [
        column.display({
          id: 'create',
          cell: ({ row }) => (row.original.key ? h(Button, { variant: 'outline', size: 'xs', onClick: () => create(row.original) }, () => t('spending.labels.create')) : null),
          meta: { align: 'end' },
        }),
      ]
    : []),
])
</script>

<template>
  <Panel :title="t('spending.labels.title')" :description="t('spending.labels.description')" flush>
    <DataTable :collection="list" :columns="columns" name="labels">
      <template #empty>
        {{ empty }}
      </template>
    </DataTable>
  </Panel>

  <ProjectDialog v-model:open="creating" :preset="preset" @saved="(project) => toast.success(t('spending.labels.created', { name: project.name }))" />
</template>
