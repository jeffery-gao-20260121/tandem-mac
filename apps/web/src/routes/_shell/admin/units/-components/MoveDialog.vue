<script setup lang="ts">
import type { Unit } from '@tandem/models/api'
import { within } from '@tandem/common'
import { Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { useListUnits } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldLabel } from '@tandem/shadcn/components/field'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { branches } from '../../../../../utils'

const props = defineProps<{ unit: Unit }>()

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ move: [parent: string | null] }>()

const { t } = useI18n()
const allows = useAccess()

const { data: units } = useListUnits()

const parent = ref('')
const targets = computed(() => [
  ...(allows({ permission: 'iam.units.write', anchors: ['organization'] }) ? [{ value: '', label: t('units.top') }] : []),
  ...branches((units.value ?? []).filter((item) => !within(item.path, props.unit.path))).filter((option) => allows({ permission: 'iam.units.write', anchors: [`unit:${option.value}`] })),
])

function submit() {
  emit('move', parent.value || null)
  open.value = false
}

watch(open, (value) => {
  if (value) parent.value = props.unit.parent ?? ''
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <form class="grid gap-6" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ t('units.relocate', { name: unit.name }) }}</DialogTitle>
          <DialogDescription>{{ unit.path }}</DialogDescription>
        </DialogHeader>
        <Field>
          <FieldLabel>{{ t('units.parent') }}</FieldLabel>
          <Picker v-model="parent" class="w-full" :options="targets" :label="t('units.parent')" />
          <FieldDescription>{{ t('units.carry') }}</FieldDescription>
        </Field>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="parent === (unit.parent ?? '')">
            {{ t('units.move') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
