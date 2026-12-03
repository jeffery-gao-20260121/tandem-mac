<script setup lang="ts">
import { FolderKanban } from '@lucide/vue'
import { Picker } from '@tandem/components'
import { useListReportScopes } from '@tandem/queries/api'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const model = defineModel<string>({ required: true })

const { t } = useI18n()

const { data: choices } = useListReportScopes()

const options = computed(() => [
  { value: '', label: t('report.projects') },
  ...(choices.value?.filters ?? []).map((project) => ({ value: project.slug, label: project.name, detail: project.archived_at ? t('lifecycle.archived') : project.slug })),
  { value: 'none', label: t('ui.unattributed') },
])
</script>

<template>
  <Picker v-model="model" class="w-52" :options="options" :label="t('report.project')" :icon="FolderKanban" />
</template>
