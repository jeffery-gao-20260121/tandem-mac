<script setup lang="ts">
import { Page } from '@tandem/components'
import { useGetMyReport } from '@tandem/queries/api'
import { getRouteApi } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { Range, Usage } from '../../../components'

const route = getRouteApi('/_shell/me/')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()

const { data: report } = useGetMyReport(() => ({ range: search.value.range }))
</script>

<template>
  <Page :title="t('shell.pages.me.report')" :description="t('report.description')">
    <template #filters>
      <Range :model-value="search.range" :span="report?.range" @update:model-value="(range) => navigate({ search: { range }, replace: true })" />
    </template>

    <Usage :range="search.range" />
  </Page>
</template>
