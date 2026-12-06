<script setup lang="ts">
import type { Project } from '@tandem/models/api'
import { Plus } from '@lucide/vue'
import { columnHelper, DataTable, Meter, Panel } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { useListProjects } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { useNavigate } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ProjectDialog } from '../../../../../components'

const props = defineProps<{ path: string | null; writable: boolean }>()

const { t } = useI18n()
const formats = useFormats()
const navigate = useNavigate()

const { data, isPending, error } = useListProjects(() => ({ unit: props.path ? [props.path] : undefined, limit: 200 }))

const projects = computed(() => (data.value?.items ?? []).filter((project) => project.unit === props.path))
const placeholder = usePlaceholder({ isPending, error }, () => t('unit.unowned'))
const creating = ref(false)

const column = columnHelper<Project>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.project'),
    cell: ({ row }) => h('span', { class: 'flex flex-col' }, [h('span', { class: 'font-medium' }, row.original.name), h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.slug)]),
  }),
  column.accessor('kind', { header: () => t('term.kind'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Badge, { variant: getValue() === 'active' ? 'green' : 'gray', dot: true }, () => t(`lifecycle.${getValue()}`)) }),
  column.accessor('budget', { header: () => t('term.budget'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('spent', {
    header: () => t('term.spent'),
    cell: ({ row }) =>
      row.original.budget
        ? h(Meter, { value: row.original.spent === null ? null : row.original.spent / row.original.budget, label: t('term.spent'), format: () => formats.currency(row.original.spent), class: 'ml-auto w-36' })
        : formats.currency(row.original.spent),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Panel :title="t('unit.projects')" :description="t('unit.owned')" flush>
    <template v-if="writable" #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="creating = true">
        <Plus class="text-muted-foreground" />
        {{ t('projects.create') }}
      </Button>
    </template>
    <DataTable :columns="columns" :data="projects" :sortable="false" @open="(project) => navigate({ to: '/admin/projects/$project', params: { project: project.slug } })">
      <template #empty>
        {{ placeholder }}
      </template>
    </DataTable>
    <ProjectDialog v-model:open="creating" :preset="{ unit: path ?? undefined }" />
  </Panel>
</template>
