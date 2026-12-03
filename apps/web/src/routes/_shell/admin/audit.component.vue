<script setup lang="ts">
import { Page } from '@tandem/components'
import { useListAudits } from '@tandem/queries/api'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { Audits } from '../../../components'

const route = getRouteApi('/_shell/admin/audit')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()

const { data, isPending, error } = useListAudits(
  () => ({ actor: search.value.actor || undefined, action: search.value.action || undefined, target: search.value.target || undefined, days: search.value.days, page: search.value.page }),
  { query: { placeholderData: keepPreviousData } },
)
</script>

<template>
  <Page :title="t('shell.pages.admin.audit')" :description="t('audit.note')">
    <Audits :result="data" :pending="isPending" :error="error" :filters="search" @update="(patch) => navigate({ search: (prev) => ({ ...prev, page: 1, ...patch }), replace: true })" />
  </Page>
</template>
