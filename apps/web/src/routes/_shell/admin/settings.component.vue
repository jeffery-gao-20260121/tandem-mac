<script setup lang="ts">
import type { Options } from '@tandem/models/api'
import { Waypoints } from '@lucide/vue'
import { anchors, covers, parse } from '@tandem/common'
import { Page, palette, Strip } from '@tandem/components'
import { useAccess, useFormats } from '@tandem/composables'
import { useGetMe, useListProjects, useListSettings, useListUnits } from '@tandem/queries/api'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ScopePicker } from '../../../components'
import { useRegistry } from '../../../composables'
import { Settings } from './-components'
import { counted, nodes } from '../../../utils'

const route = getRouteApi('/_shell/admin/settings')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()
const allows = useAccess()
const { registry, settings: catalog } = useRegistry()

const { data: me } = useGetMe()
const { data: units } = useListUnits({ query: { enabled: computed(() => allows({ permission: 'iam.units.read' })) } })
const { data: projects } = useListProjects(() => ({ limit: 200 }), { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })

const readable = computed(() => nodes(me.value?.permissions ?? [], 'iam.settings.read'))
const covered = (targets: string[]) => readable.value.some((scope) => targets.some((target) => covers(scope, target)))
const choices = computed<Options>(() => {
  const held = readable.value.map(parse)
  return {
    organization: readable.value.includes('organization'),
    units: units.value?.filter((unit) => covered([`unit:${unit.path}`])) ?? held.filter((scope) => scope.type === 'unit').map((scope) => ({ path: scope.value, parent: null, name: scope.value, kind: '' })),
    projects:
      projects.value?.items.filter((project) => covered(anchors(`project:${project.slug}`, project.unit))) ??
      held.filter((scope) => scope.type === 'project').map((scope) => ({ slug: scope.value, name: scope.value, kind: '', unit: null, archived_at: null })),
    reports: false,
    filters: [],
  }
})

const formats = useFormats()
const { data: settings } = useListSettings(() => ({ node: search.value.node }))
const metrics = computed(() => {
  const list = settings.value ?? []
  const own = list.filter((item) => item.origin === search.value.node).length
  const defaults = list.filter((item) => item.origin === null).length
  const categories = new Map<string, number>()
  for (const item of list) {
    const category = catalog.value.get(item.key)?.category
    if (category) categories.set(category, (categories.get(category) ?? 0) + 1)
  }
  const parts = [...categories].map(([category, value], index) => ({ label: t(`category.${category}`), value, color: palette[index % palette.length] }))
  return [
    { label: t('settings.total'), value: formats.integer(list.length), parts: counted(parts, formats.integer), detail: t('settings.chain') },
    {
      label: t('settings.own'),
      value: formats.integer(own),
      hint: t('settings.here'),
      detail: own ? t('settings.here') : t('settings.none'),
      ticks: { value: own, total: list.length, labels: [t('settings.mine', { n: formats.integer(own) }), t('settings.count', { n: formats.integer(list.length) })] as [string, string] },
    },
    {
      label: t('settings.passed'),
      value: formats.integer(list.length - own - defaults),
      detail: t('settings.upstream'),
      ticks: { value: list.length - own - defaults, total: list.length, labels: [t('settings.inheriting', { n: formats.integer(list.length - own - defaults) }), t('settings.count', { n: formats.integer(list.length) })] as [string, string], color: 'var(--chart-2)' },
    },
    {
      label: t('settings.default'),
      value: formats.integer(defaults),
      detail: defaults ? t('settings.registry') : t('settings.customized'),
      ticks: { value: defaults, total: list.length, labels: [t('settings.defaulting', { n: formats.integer(defaults) }), t('settings.count', { n: formats.integer(list.length) })] as [string, string], color: 'var(--chart-3)' },
    },
  ]
})

const types = computed(() => [...new Set((registry.value?.settings ?? []).flatMap((item) => item.nodes))])
const targets = computed(() => {
  const target = parse(search.value.node)
  return target.type === 'project' ? anchors(search.value.node, projects.value?.items.find((project) => project.slug === target.value)?.unit) : [search.value.node]
})
</script>

<template>
  <Page :title="t('shell.pages.admin.settings')" :description="t('settings.description')">
    <template #filters>
      <ScopePicker :model-value="search.node" class="w-72" :types="types" :choices="choices" :label="t('settings.node')" :icon="Waypoints" @update:model-value="(node) => navigate({ search: { node }, replace: true })" />
    </template>

    <Strip :items="metrics" />

    <Settings :node="search.node" :writable="allows({ permission: 'iam.settings.write', anchors: targets })" />
  </Page>
</template>
