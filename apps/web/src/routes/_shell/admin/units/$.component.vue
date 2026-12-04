<script setup lang="ts">
import type { Operation } from './-components'
import { ArrowLeft, ArrowUpRight, Plus } from '@lucide/vue'
import { lineage, midnight, within } from '@tandem/common'
import { Metric, Page, Panel, Strip } from '@tandem/components'
import { useAccess, useFormats } from '@tandem/composables'
import { useGetOrgOverview, useListBindings, useListMembers, useListOrgMembers, useListProjects, useListSettings, useListUnits } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@tandem/shadcn/components/breadcrumb'
import { Button } from '@tandem/shadcn/components/button'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { getRouteApi, Link, useNavigate } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { useFigures, useNames } from '../../../../composables'
import { BindingDialog, Bindings, Settings } from '../-components'
import { Actions, Children, Members, Operations, Projects, rollup } from './-components'

const route = getRouteApi('/_shell/admin/units/$')
const params = route.useParams()
const search = route.useSearch()
const navigate = route.useNavigate()
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { unit: name } = useNames()

const path = computed(() => (params.value._splat && params.value._splat !== '*' ? params.value._splat : null))
const node = computed(() => (path.value ? `unit:${path.value}` : 'organization'))
const can = (permission: string) => allows({ permission, anchors: [node.value] })

const { data: units, isPending: loading } = useListUnits()
const unit = computed(() => units.value?.find((item) => item.path === path.value))
const known = computed(() => (path.value === null ? can('iam.units.read') : loading.value || !!unit.value))
const title = computed(() => unit.value?.name ?? (path.value ? name(path.value) : t('scope.organization')))

const reportable = computed(() => known.value && can('tandem.reports.read'))
const { data: overview } = useGetOrgOverview(() => ({ scope: node.value, range: 'week' }), { query: { enabled: reportable } })
const { data: activity } = useListOrgMembers(() => ({ scope: node.value, range: 'recent', limit: 200 }), { query: { enabled: reportable } })
const { data: roster } = useListMembers(() => ({ unit: path.value ? [path.value] : undefined, status: ['active' as const], limit: 200 }), { query: { enabled: computed(() => known.value && can('iam.members.read')) } })
const members = computed(() => roster.value?.items)
const { data: bindings } = useListBindings(() => ({ node: node.value, relation: ['own' as const], limit: 1 }), { query: { enabled: computed(() => known.value && can('iam.bindings.read')) } })
const { data: settings } = useListSettings(() => ({ node: node.value }), { query: { enabled: computed(() => known.value && can('iam.settings.read')) } })
const { data: catalog } = useListProjects(() => ({ unit: path.value ? [path.value] : undefined, limit: 200 }), { query: { enabled: computed(() => known.value && can('iam.projects.read')) } })
const projects = computed(() => catalog.value?.items)

const usage = computed(() => activity.value?.items ?? [])
const children = computed(() => {
  const list = units.value ?? []
  return list
    .filter((item) => item.parent === path.value)
    .sort((a, b) => a.name.localeCompare(b.name))
    .map((item) => ({
      path: item.path,
      name: item.name,
      kind: item.kind,
      members: list.filter((other) => within(other.path, item.path)).reduce((sum, other) => sum + other.members, 0),
      children: list.filter((other) => other.parent === item.path).length,
      ...(activity.value ? rollup(usage.value, item.path) : {}),
    }))
})
const ancestors = computed(() => [
  ...(path.value && allows({ permission: 'iam.units.read', anchors: ['organization'] }) ? [{ path: '*', label: t('scope.organization') }] : []),
  ...(path.value ? lineage(path.value).slice(0, -1).filter((step) => units.value?.some((item) => item.path === step)).map((step) => ({ path: step, label: name(step) })) : []),
])

const { tiles } = useFigures(overview)
const strip = computed(() => {
  const summary = rollup(usage.value, path.value)
  const seats = t('ui.seats', { n: formats.integer(overview.value?.funnel.seats) })
  return [
    { label: t('term.members'), value: formats.integer(summary.names.length), detail: t(path.value ? 'unit.direct' : 'unit.unassigned', { n: formats.integer(summary.direct) }) },
    ...(['active_rate', 'coverage'] as const).flatMap((key) => (tiles.value[key] ? [{ ...tiles.value[key], detail: seats }] : [])),
  ]
})
const trends = computed(() => (['users', 'turns', 'tokens'] as const).flatMap((key) => (tiles.value[key] ? [tiles.value[key]] : [])))

const tabs = computed(() => [
  ...(can('iam.members.read') ? [{ value: 'members' as const, label: t('term.members'), count: members.value?.length }] : []),
  ...(can('iam.bindings.read') ? [{ value: 'bindings' as const, label: t('term.bindings'), count: bindings.value?.total }] : []),
  ...(can('iam.settings.read') ? [{ value: 'settings' as const, label: t('term.settings'), count: settings.value?.filter((item) => item.origin === node.value).length }] : []),
  { value: 'children' as const, label: t('term.children'), count: units.value ? children.value.length : undefined },
  ...(can('iam.projects.read') ? [{ value: 'projects' as const, label: t('term.projects'), count: projects.value?.filter((item) => item.unit === path.value).length }] : []),
])
const tab = computed(() => (tabs.value.some((item) => item.value === search.value.tab) ? search.value.tab : (tabs.value[0]?.value ?? 'children')))
const empty = computed(() => !!unit.value && !unit.value.members && !children.value.length)

useCrumb(title)

const operation = ref<Operation>()
const adding = ref(false)

function done(kind: Operation['kind'], next: string | null) {
  if (kind === 'remove') go({ to: '/admin/units/$', params: { _splat: unit.value?.parent ?? '*' } })
  else if (kind === 'create') navigate({ search: { tab: 'children' }, replace: true })
  else if (next && next !== path.value) go({ to: '/admin/units/$', params: { _splat: next }, replace: true })
}
</script>

<template>
  <Page v-if="!known" :title="params._splat ?? ''">
    <Panel :title="t('unit.missing')">
      <p class="text-muted-foreground">
        {{ t('unit.gone') }}
      </p>
      <Button variant="outline" size="sm" class="w-fit font-normal" as-child>
        <Link to="/admin/units">
          <ArrowLeft class="text-muted-foreground" />
          {{ t('unit.back') }}
        </Link>
      </Button>
    </Panel>
  </Page>

  <Page v-else :title="title" :description="path ? undefined : t('units.root')">
    <template v-if="path" #description>
      <Breadcrumb>
        <BreadcrumbList class="flex-nowrap gap-1 text-[13px] sm:gap-1">
          <template v-for="step in ancestors" :key="step.path">
            <BreadcrumbItem>
              <BreadcrumbLink as-child>
                <Link to="/admin/units/$" :params="{ _splat: step.path }">
                  {{ step.label }}
                </Link>
              </BreadcrumbLink>
            </BreadcrumbItem>
            <BreadcrumbSeparator />
          </template>
          <BreadcrumbItem>
            <BreadcrumbPage class="font-mono text-xs text-muted-foreground">
              {{ path }}
            </BreadcrumbPage>
          </BreadcrumbItem>
          <BreadcrumbItem v-if="unit?.kind" class="ml-1">
            <Badge variant="gray">{{ unit.kind }}</Badge>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>
    </template>

    <template #actions>
      <Button v-if="can('iam.bindings.write')" size="sm" @click="adding = true">
        <Plus />
        {{ t('bindings.create') }}
      </Button>
      <Actions :unit="unit" :empty="empty" @operate="(next) => (operation = next)" />
    </template>

    <section v-if="reportable" class="flex flex-col gap-3">
      <header class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <h2 class="text-[15px] font-semibold tracking-tight">
          {{ t('range.week') }}
        </h2>
        <span v-if="overview" class="text-xs text-muted-foreground tabular-nums">{{ d(midnight(overview.range.from), 'day') }} – {{ d(midnight(overview.range.to), 'day') }}</span>
        <Button variant="link" size="xs" class="ml-auto h-auto px-0 font-normal" as-child>
          <Link to="/org" :search="{ scope: node }">
            {{ t('unit.overview') }}
            <ArrowUpRight />
          </Link>
        </Button>
      </header>
      <template v-if="overview && activity">
        <Strip :items="strip" />
        <div class="grid gap-4 sm:grid-cols-3">
          <Metric v-for="tile in trends" :key="tile.label" v-bind="tile" />
        </div>
      </template>
      <div v-else class="grid gap-4 sm:grid-cols-3">
        <Skeleton v-for="index in 6" :key="index" class="h-32 rounded-xl bg-foreground/6" />
      </div>
    </section>

    <Tabs :model-value="tab" class="gap-4" @update:model-value="(next) => navigate({ search: { tab: next as typeof search.tab }, replace: true })">
      <TabsList>
        <TabsTrigger v-for="item in tabs" :key="item.value" :value="item.value" class="px-3">
          {{ item.label }}
          <Badge v-if="item.count !== undefined" variant="count">{{ formats.integer(item.count) }}</Badge>
        </TabsTrigger>
      </TabsList>
      <TabsContent value="members">
        <Members :path="path" :activity="usage" />
      </TabsContent>
      <TabsContent value="bindings">
        <Bindings :params="{ node }" :creatable="can('iam.bindings.write')" @create="adding = true" />
      </TabsContent>
      <TabsContent value="settings">
        <Settings :node="node" :writable="can('iam.settings.write')" />
      </TabsContent>
      <TabsContent value="children">
        <Children :items="children" :writable="can('iam.units.write')" @create="operation = { kind: 'create', parent: path ?? '' }" />
      </TabsContent>
      <TabsContent value="projects">
        <Projects :path="path" :writable="can('iam.projects.write')" />
      </TabsContent>
    </Tabs>

    <Operations v-model="operation" @done="done" />
    <BindingDialog v-model:open="adding" :scope="node" />
  </Page>
</template>
