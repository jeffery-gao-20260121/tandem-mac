<script setup lang="ts">
import type { Project } from '@tandem/models/api'
import { Plus, Search } from '@lucide/vue'
import { columnHelper, DataTable, Meter, Page, Panel, Segment, Tag } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { useListProjects } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../../composables'
import { ProjectDialog } from '../-components'

const route = getRouteApi('/_shell/admin/projects/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const go = useNavigate()

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { unit } = useNames()

const { data: projects, isPending, error } = useListProjects(() => (search.value.status === 'all' ? {} : { status: search.value.status }))

const placeholder = usePlaceholder({ isPending, error }, () => t('projects.empty'))
const statuses = computed(() => (['active', 'archived', 'all'] as const).map((value) => ({ value, label: value === 'all' ? t('ui.all') : t(`lifecycle.${value}`) })))
const creating = ref(false)

const column = columnHelper<Project>()
const columns = column.columns([
  column.accessor((project) => `${project.name} ${project.slug}`, {
    id: 'project',
    header: () => t('term.project'),
    cell: ({ row }) => h('span', { class: 'flex flex-col' }, [h('span', { class: 'font-medium' }, row.original.name), h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.slug)]),
  }),
  column.accessor('kind', { header: () => t('term.kind'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true } }),
  column.accessor('unit', {
    header: () => t('term.owner'),
    cell: ({ getValue }) => {
      const path = getValue()
      return path === null ? h('span', { class: 'text-muted-foreground' }, t('scope.organization')) : h('span', { class: 'flex flex-col' }, [h('span', unit(path)), h('span', { class: 'font-mono text-xs text-muted-foreground' }, path)])
    },
  }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Tag, { tone: getValue() === 'active' ? 'green' : 'gray', dot: true }, () => t(`lifecycle.${getValue()}`)) }),
  column.accessor('rules', { header: () => t('term.rules'), cell: ({ getValue }) => formats.integer(getValue().length), meta: { align: 'end' } }),
  column.accessor('budget', { header: () => t('term.budget'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('spent', {
    header: () => t('term.spent'),
    cell: ({ row }) => {
      const { budget, spent } = row.original
      if (!budget || spent === null) return formats.currency(spent)
      return h(Meter, { value: spent / budget, over: spent > budget, label: t('term.spent'), format: () => formats.currency(spent), class: 'ml-auto w-40' })
    },
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.projects')" :description="t('projects.description')">
    <template #actions>
      <InputGroup class="h-8 w-52">
        <InputGroupInput :model-value="search.query" class="text-[13px]" :placeholder="t('projects.search')" :aria-label="t('projects.search')" @update:model-value="(query: string | number) => update({ query: String(query) })" />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
      <Segment :model-value="search.status" :options="statuses" :label="t('term.status')" @update:model-value="(status) => update({ status })" />
      <Button v-if="allows({ permission: 'iam.projects.write' })" size="sm" @click="creating = true">
        <Plus />
        {{ t('projects.create') }}
      </Button>
    </template>

    <Panel :title="t('projects.list')" :description="t('projects.note')" flush>
      <DataTable :columns="columns" :data="projects ?? []" :search="search.query" :sortable="false" @open="(project) => go({ to: '/admin/projects/$project', params: { project: project.slug } })">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <ProjectDialog v-model:open="creating" @saved="(project) => go({ to: '/admin/projects/$project', params: { project: project.slug } })" />
  </Page>
</template>
