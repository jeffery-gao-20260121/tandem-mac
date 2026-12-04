<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ selection: string[] }>()

const emit = defineEmits<{ copied: [] }>()

const { t } = useI18n()
const copy = useCopy()

function run() {
  copy(props.selection.join(', '))
  emit('copied')
}
</script>

<template>
  <Button variant="secondary" size="sm" @click="run">
    <Copy />
    {{ t('ui.emails') }}
  </Button>
</template>
