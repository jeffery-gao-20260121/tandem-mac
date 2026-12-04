<script setup lang="ts">
import type { Operation } from './operation'
import { Confirm } from '@tandem/components'
import { useDeleteUnit, useUpdateUnit } from '@tandem/queries/api'
import { computed, defineAsyncComponent, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../../../composables'

const MoveDialog = defineAsyncComponent(() => import('./MoveDialog.vue'))
const UnitDialog = defineAsyncComponent(() => import('./UnitDialog.vue'))

const operation = defineModel<Operation | undefined>({ required: true })

const emit = defineEmits<{ done: [kind: Operation['kind'], path: string | null] }>()

const { t } = useI18n()
const { unit: name } = useNames()

const { mutate: update } = useUpdateUnit()
const { mutate: remove } = useDeleteUnit()

const target = ref<string | null>(null)
const moving = ref(false)

const subject = computed(() => (operation.value && 'unit' in operation.value ? operation.value.unit : undefined))
const state = (kind: Operation['kind']) =>
  computed({
    get: () => operation.value?.kind === kind && !moving.value,
    set: (open: boolean) => {
      if (!open && operation.value?.kind === kind && !moving.value) operation.value = undefined
    },
  })
const creating = state('create')
const editing = state('edit')
const relocating = state('move')
const removing = state('remove')
const confirming = computed({
  get: () => moving.value,
  set: (open: boolean) => {
    if (open) return
    moving.value = false
    operation.value = undefined
  },
})

function ask(parent: string | null) {
  target.value = parent
  moving.value = true
}

function move() {
  const unit = subject.value
  if (unit) update({ unit: encodeURIComponent(unit.path), data: { parent: target.value } }, { onSuccess: (moved) => emit('done', 'move', moved.path) })
}

function erase() {
  const unit = subject.value
  if (unit) remove({ unit: encodeURIComponent(unit.path) }, { onSuccess: () => emit('done', 'remove', null) })
}
</script>

<template>
  <UnitDialog v-model:open="creating" :parent="operation?.kind === 'create' ? operation.parent : ''" @saved="(unit) => emit('done', 'create', unit.path)" />
  <template v-if="subject">
    <UnitDialog v-model:open="editing" :unit="subject" @saved="(unit) => emit('done', 'edit', unit.path)" />
    <MoveDialog v-model:open="relocating" :unit="subject" @move="ask" />
    <Confirm
      v-model:open="confirming"
      :title="t('units.moving', { name: subject.name, parent: target === null ? t('units.top') : name(target) })"
      :description="t('units.effect')"
      :action="t('units.move')"
      variant="default"
      @confirm="move"
    />
    <Confirm v-model:open="removing" :title="t('units.remove.title', { name: subject.name })" :description="t('units.remove.detail')" :action="t('ui.delete')" @confirm="erase" />
  </template>
</template>
