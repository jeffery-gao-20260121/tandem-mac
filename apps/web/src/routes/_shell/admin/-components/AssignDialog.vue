<script setup lang="ts">
import type { Option } from '@tandem/components'
import { Picker } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ title: string; description: string; label: string; options: Option[]; pending?: boolean }>()

const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ pick: [value: string] }>()

const { t } = useI18n()
const value = ref('')

watch(open, () => (value.value = props.options[0]?.value ?? ''))
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <Picker v-model="value" :options="options" :label="label" />
      <DialogFooter>
        <Button variant="outline" @click="open = false">{{ t('ui.cancel') }}</Button>
        <Button :disabled="!value || pending" @click="emit('pick', value)">{{ t('ui.save') }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
