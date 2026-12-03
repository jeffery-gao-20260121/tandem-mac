<script setup lang="ts">
import { Building2 } from '@lucide/vue'
import { Page, Picker } from '@tandem/components'
import { useListSystemAudits, useListSystemOrganizations } from '@tandem/queries/api'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Audits } from '../../../components'

const route = getRouteApi('/_shell/system/audit')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, page: 1, ...patch }), replace: true })

const { t } = useI18n()

const { data: organizations } = useListSystemOrganizations()
const { data, isPending, error } = useListSystemAudits(
  () => ({
    organization: search.value.organization || undefined,
    actor: search.value.actor || undefined,
    action: search.value.action || undefined,
    target: search.value.target || undefined,
    days: search.value.days,
    page: search.value.page,
  }),
  { query: { placeholderData: keepPreviousData } },
)

const names = computed(() => new Map((organizations.value ?? []).map((item) => [item.id, item.name])))
const options = computed(() => [{ value: '', label: t('audit.everywhere') }, ...(organizations.value ?? []).map((item) => ({ value: item.id, label: item.name }))])
</script>

<template>
  <Page :title="t('shell.pages.system.audit')" :description="t('audit.records')">
    <Audits :result="data" :pending="isPending" :error="error" :filters="search" :organizations="names" @update="update">
      <Picker :model-value="search.organization" class="w-52" :options="options" :label="t('audit.organization')" :icon="Building2" @update:model-value="(organization) => update({ organization })" />
    </Audits>
  </Page>
</template>
