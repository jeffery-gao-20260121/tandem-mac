<script setup lang="ts">
import { FolderTree } from '@lucide/vue'
import { Choice } from '@tandem/components'
import { useI18n } from 'vue-i18n'
import { useNamespaces } from '../composables'

const model = defineModel<string>({ required: true })

const { t } = useI18n()
const { options } = useNamespaces()
</script>

<template>
  <Choice v-model="model" :options="options" :label="t('scope.label')" :icon="FolderTree" />
</template>
