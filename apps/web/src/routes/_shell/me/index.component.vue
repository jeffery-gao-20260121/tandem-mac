<script setup lang="ts">
import { Download } from '@lucide/vue'
import { Choice, Page } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { Compare } from '@tandem/models'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Range from '../../../components/Range.vue'
import Usage from '../../../components/Usage.vue'

const route = getRouteApi('/_shell/me/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t } = useI18n()

const projects = computed(() => [{ value: 'all', label: t('report.projects') }, ...['tandem', 'billing-api', 'portal-web', 'halo-soc2'].map((value) => ({ value, label: value }))])
const models = computed(() => [{ value: 'all', label: t('report.models') }, ...['Opus', 'Sonnet', 'Haiku'].map((value) => ({ value, label: value }))])
const compares = useOptions('compare', Compare.options)
</script>

<template>
  <Page :title="t('shell.pages.report')" :description="t('report.description')">
    <template #actions>
      <Range :model-value="search.range" @update:model-value="(range) => update({ range })" />
      <Choice :model-value="search.project" :options="projects" :label="t('term.project')" @update:model-value="(project) => update({ project })" />
      <Choice :model-value="search.model" :options="models" :label="t('term.model')" @update:model-value="(model) => update({ model })" />
      <Choice :model-value="search.compare" :options="compares" :label="t('term.compare')" fixed @update:model-value="(compare) => update({ compare })" />
      <Button size="sm">
        <Download />
        {{ t('ui.export') }}
      </Button>
    </template>

    <Usage :range="search.range" :compare="search.compare" />
  </Page>
</template>
