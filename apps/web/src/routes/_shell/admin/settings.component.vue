<script setup lang="ts">
import { Waypoints } from '@lucide/vue'
import { anchors, parse } from '@tandem/common'
import { Page } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { useListProjects } from '@tandem/queries/api'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ScopePicker } from '../../../components'
import { useRegistry } from '../../../composables'
import { Settings } from './-components'

const route = getRouteApi('/_shell/admin/settings')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()
const allows = useAccess()
const { registry } = useRegistry()

const { data: projects } = useListProjects(undefined, { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })

const types = computed(() => [...new Set((registry.value?.settings ?? []).flatMap((item) => item.nodes))])
const nodes = computed(() => {
  const target = parse(search.value.node)
  return target.type === 'project' ? anchors(search.value.node, projects.value?.find((project) => project.slug === target.value)?.unit) : [search.value.node]
})
</script>

<template>
  <Page :title="t('shell.pages.admin.settings')" :description="t('settings.description')">
    <template #filters>
      <ScopePicker :model-value="search.node" class="w-72" :types="types" :label="t('settings.node')" :icon="Waypoints" @update:model-value="(node) => navigate({ search: { node }, replace: true })" />
    </template>

    <Settings :node="search.node" :writable="allows({ permission: 'iam.settings.write', anchors: nodes })" />
  </Page>
</template>
