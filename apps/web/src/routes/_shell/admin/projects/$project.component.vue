<script setup lang="ts">
import { Archive, ArchiveRestore, ArrowLeft, ArrowUpRight, Ellipsis, Pencil, Plus } from '@lucide/vue'
import { anchors } from '@tandem/common'
import { Chart, Confirm, Meter, Metric, Page, palette, Panel } from '@tandem/components'
import { useAccess, useFormats } from '@tandem/composables'
import { useGetOrgOverview, useListBindings, useListProjects, useListSettings, useUpdateProject } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { useFigures, useNames } from '../../../../composables'
import { ProjectDialog } from '../../../../components'
import { BindingDialog, Bindings, Settings } from '../-components'
import { Rules } from './-components'

const route = getRouteApi('/_shell/admin/projects/$project')
const params = route.useParams()
const search = route.useSearch()
const navigate = route.useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { unit: name } = useNames()

const { data: catalog, isPending } = useListProjects(() => ({ limit: 200 }))
const projects = computed(() => catalog.value?.items)
const { mutate: update } = useUpdateProject()

const project = computed(() => projects.value?.find((item) => item.slug === params.value.project))
const node = computed(() => `project:${params.value.project}`)
const can = (permission: string) => allows({ permission, anchors: anchors(node.value, project.value?.unit) })

const { data: settings } = useListSettings(() => ({ node: node.value }), { query: { enabled: computed(() => !!project.value && can('iam.settings.read')) } })
const { data: bindings } = useListBindings(() => ({ node: node.value, relation: ['own' as const], limit: 1 }), { query: { enabled: computed(() => !!project.value && can('iam.bindings.read')) } })

const reports = computed(() => !!project.value && can('tandem.reports.read'))
const { data: overview } = useGetOrgOverview(() => ({ scope: node.value, range: 'week' as const }), { query: { enabled: reports } })
const { tiles, labels, titles, partial, series, figure } = useFigures(overview)
const metrics = computed(() => (['turns', 'users', 'cost'] as const).flatMap((name) => (tiles.value[name] ? [tiles.value[name]] : [])))
const cost = computed(() => {
  const item = figure('cost')
  return item ? [series('cost', item.series, palette[0], 'area')] : []
})

const title = computed(() => project.value?.name ?? params.value.project)
const over = computed(() => !!project.value?.budget && project.value.spent !== null && project.value.spent > project.value.budget)
const tabs = computed(() => [
  { value: 'overview' as const, label: t('project.overview'), count: undefined },
  { value: 'rules' as const, label: t('term.rules'), count: project.value?.rules.length },
  ...(can('iam.settings.read') ? [{ value: 'settings' as const, label: t('term.settings'), count: settings.value?.filter((item) => item.origin === node.value).length }] : []),
  ...(can('iam.bindings.read') ? [{ value: 'bindings' as const, label: t('term.bindings'), count: bindings.value?.total }] : []),
])
const tab = computed(() => (tabs.value.some((item) => item.value === search.value.tab) ? search.value.tab : 'overview'))

useCrumb(title)

const editing = ref(false)
const adding = ref(false)
const confirming = ref(false)

function toggle() {
  if (project.value) update({ project: project.value.slug, data: { status: project.value.status === 'active' ? 'archived' : 'active' } })
}
</script>

<template>
  <Page v-if="!project && !isPending" :title="params.project">
    <Panel :title="t('project.missing')">
      <p class="text-muted-foreground">
        {{ t('project.gone') }}
      </p>
      <Button variant="outline" size="sm" class="w-fit font-normal" as-child>
        <Link to="/admin/projects">
          <ArrowLeft class="text-muted-foreground" />
          {{ t('project.back') }}
        </Link>
      </Button>
    </Panel>
  </Page>

  <Page v-else :title="title">
    <template v-if="project" #description>
      <span class="flex flex-wrap items-center gap-2">
        <span class="font-mono text-xs">{{ project.slug }}</span>
        <Badge variant="gray" v-if="project.kind">
          {{ project.kind }}
        </Badge>
        <span>{{ project.unit === null ? t('scope.organization') : name(project.unit) }}</span>
        <Badge :variant="project.status === 'active' ? 'green' : 'gray'" dot>
          {{ t(`lifecycle.${project.status}`) }}
        </Badge>
      </span>
    </template>

    <template #actions>
      <Button v-if="can('iam.bindings.write')" size="sm" @click="adding = true">
        <Plus />
        {{ t('bindings.create') }}
      </Button>
      <DropdownMenu v-if="project && can('iam.projects.write')">
        <DropdownMenuTrigger as-child>
          <Button variant="outline" size="icon-sm" :aria-label="t('ui.actions')">
            <Ellipsis />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-44">
          <DropdownMenuItem @select="editing = true">
            <Pencil />
            {{ t('ui.edit') }}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="confirming = true">
            <component :is="project.status === 'active' ? Archive : ArchiveRestore" />
            {{ t(project.status === 'active' ? 'project.archive.action' : 'project.restore.action') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </template>

    <div v-if="project && metrics.length" class="grid gap-4 sm:grid-cols-3">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Panel v-if="reports && cost.length" :title="t('project.weekly')" :description="t('project.trend')">
      <Chart :labels="labels" :titles="titles" :series="cost" :partial="partial" :format="formats.currency" :tick="formats.dollars" :height="180" />
    </Panel>

    <Tabs v-if="project" :model-value="tab" class="gap-4" @update:model-value="(next) => navigate({ search: { tab: next as typeof search.tab }, replace: true })">
      <TabsList>
        <TabsTrigger v-for="item in tabs" :key="item.value" :value="item.value" class="px-3">
          {{ item.label }}
          <Badge v-if="item.count !== undefined" variant="count">{{ formats.integer(item.count) }}</Badge>
        </TabsTrigger>
      </TabsList>
      <TabsContent value="overview" class="grid items-stretch gap-4 lg:grid-cols-2">
        <Panel :title="t('project.budget')" :description="t('projects.soft')">
          <template v-if="can('tandem.reports.read')" #actions>
            <Button variant="link" size="xs" class="h-auto px-0 font-normal" as-child>
              <Link to="/org" :search="{ scope: node }">
                {{ t('project.report') }}
                <ArrowUpRight />
              </Link>
            </Button>
          </template>
          <dl class="grid grid-cols-2 gap-4">
            <div class="flex flex-col gap-1">
              <dt class="text-xs text-muted-foreground">
                {{ t('term.budget') }}
              </dt>
              <dd class="text-2xl leading-none font-semibold tracking-tight">
                {{ formats.currency(project.budget) }}
              </dd>
            </div>
            <div class="flex flex-col gap-1">
              <dt class="flex items-center gap-2 text-xs text-muted-foreground">
                {{ t('term.spent') }}
                <Badge v-if="over" variant="red">
                  {{ t('ui.over') }}
                </Badge>
              </dt>
              <dd class="text-2xl leading-none font-semibold tracking-tight" :class="{ 'text-bad': over }">
                {{ formats.currency(project.spent) }}
              </dd>
            </div>
          </dl>
          <Meter v-if="project.budget && project.spent !== null" :value="project.spent / project.budget" :over="over" :label="t('term.spent')" :format="formats.ratio" class="w-full" />
        </Panel>
        <Panel :title="t('project.details')">
          <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-3">
            <dt class="text-muted-foreground">
              {{ t('term.kind') }}
            </dt>
            <dd>{{ project.kind || '—' }}</dd>
            <dt class="text-muted-foreground">
              {{ t('term.owner') }}
            </dt>
            <dd>
              <Link v-if="project.unit" to="/admin/units/$" :params="{ _splat: project.unit }" class="hover:underline">
                {{ name(project.unit) }}
              </Link>
              <span v-else>{{ t('scope.organization') }}</span>
            </dd>
            <dt class="text-muted-foreground">
              {{ t('term.status') }}
            </dt>
            <dd>
              {{ t(`lifecycle.${project.status}`) }}
              <span v-if="project.archived_at" class="text-muted-foreground"> · {{ d(new Date(project.archived_at), 'time') }}</span>
            </dd>
            <dt class="text-muted-foreground">
              {{ t('term.rules') }}
            </dt>
            <dd>{{ formats.integer(project.rules.length) }}</dd>
          </dl>
        </Panel>
      </TabsContent>
      <TabsContent value="rules">
        <Rules :project="project" :writable="can('iam.projects.write')" />
      </TabsContent>
      <TabsContent value="settings">
        <Settings :node="node" :writable="can('iam.settings.write')" />
      </TabsContent>
      <TabsContent value="bindings">
        <Bindings :params="{ node }" :creatable="can('iam.bindings.write')" @create="adding = true" />
      </TabsContent>
    </Tabs>

    <template v-if="project">
      <ProjectDialog v-model:open="editing" :project="project" />
      <BindingDialog v-model:open="adding" :scope="node" />
      <Confirm
        v-model:open="confirming"
        :title="t(project.status === 'active' ? 'project.archive.title' : 'project.restore.title', { name: project.name })"
        :description="t(project.status === 'active' ? 'project.archive.detail' : 'project.restore.detail')"
        :action="t(project.status === 'active' ? 'project.archive.action' : 'project.restore.action')"
        :variant="project.status === 'active' ? 'destructive' : 'default'"
        @confirm="toggle"
      />
    </template>
  </Page>
</template>
